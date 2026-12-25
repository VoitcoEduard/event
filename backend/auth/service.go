package auth

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/user/go-expo-sample/backend/postgres"
	"golang.org/x/oauth2"
)

const sessionCookie = "__Host-admin_session"
const loginCookie = "__Host-oauth_login"

// Global role hierarchy: owner > admin > host.
const (
	RoleHost  = "host"
	RoleAdmin = "admin"
	RoleOwner = "owner"
)

var roleRank = map[string]int{RoleHost: 1, RoleAdmin: 2, RoleOwner: 3}

// HasRole reports whether userRole satisfies minRole in the global role
// hierarchy (owner >= admin >= host). Unknown roles never satisfy a
// requirement, and unknown requirements are never satisfied.
func HasRole(userRole, minRole string) bool {
	userRank, userOK := roleRank[userRole]
	minRank, minOK := roleRank[minRole]
	return userOK && minOK && userRank >= minRank
}

// ValidAssignableRole reports whether role may be assigned to a user through
// the owner-only user management API. Owner promotion stays CLI-only.
func ValidAssignableRole(role string) bool {
	return role == RoleHost || role == RoleAdmin
}

type Service struct {
	Config        Config
	Store         Store
	OAuth         *oauth2.Config
	Verifier      *oidc.IDTokenVerifier
	WebhookClient *http.Client

	reqLimitMu sync.Mutex
	reqTimes   map[string][]time.Time
}

func NewService(ctx context.Context, config Config, store Store) (*Service, error) {
	service := &Service{Config: config, Store: store}
	if config.Mode == "google" {
		provider, err := oidc.NewProvider(ctx, "https://accounts.google.com")
		if err != nil {
			return nil, fmt.Errorf("discover Google OIDC: %w", err)
		}
		service.Verifier = provider.Verifier(&oidc.Config{ClientID: config.ClientID})
		service.OAuth = &oauth2.Config{
			ClientID: config.ClientID, ClientSecret: config.Secret,
			Endpoint: provider.Endpoint(), RedirectURL: config.BaseURL + "/auth/google/callback",
			Scopes: []string{oidc.ScopeOpenID, "email", "profile"},
		}
	}
	return service, nil
}

func (s *Service) secure() bool { return strings.HasPrefix(s.Config.BaseURL, "https://") }

func (s *Service) cookieName(name string) string {
	if s.secure() {
		return name
	}
	return strings.TrimPrefix(name, "__Host-") + "_dev"
}

func (s *Service) setCookie(w http.ResponseWriter, name, value string, expiry time.Time) {
	http.SetCookie(w, &http.Cookie{Name: s.cookieName(name), Value: value, Path: "/", HttpOnly: true, Secure: s.secure(), SameSite: http.SameSiteLaxMode, Expires: expiry})
}

func (s *Service) clearCookie(w http.ResponseWriter, name string) {
	http.SetCookie(w, &http.Cookie{Name: s.cookieName(name), Path: "/", HttpOnly: true, Secure: s.secure(), SameSite: http.SameSiteLaxMode, MaxAge: -1})
}

func (s *Service) sessionToken(r *http.Request) string {
	c, err := r.Cookie(s.cookieName(sessionCookie))
	if err != nil {
		return ""
	}
	return c.Value
}

func (s *Service) Token(r *http.Request) string { return s.sessionToken(r) }

func (s *Service) Current(r *http.Request) (Session, User, error) {
	return s.Store.Resolve(r.Context(), s.sessionToken(r))
}

func (s *Service) sameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	return origin == s.Config.BaseURL
}

func unsafeMethod(method string) bool {
	return method != http.MethodGet && method != http.MethodHead && method != http.MethodOptions
}

func (s *Service) AuthorizeRole(w http.ResponseWriter, r *http.Request, minRole string) (Session, User, bool) {
	session, user, err := s.Current(r)
	if errors.Is(err, ErrNoSession) {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return Session{}, User{}, false
	}
	if err != nil {
		http.Error(w, "Session unavailable", http.StatusServiceUnavailable)
		return Session{}, User{}, false
	}
	if user.Status != "active" || !HasRole(user.Role, minRole) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return Session{}, User{}, false
	}
	if unsafeMethod(r.Method) && (!s.sameOrigin(r) || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-CSRF-Token")), []byte(session.CSRF)) != 1) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return Session{}, User{}, false
	}
	return session, user, true
}

func (s *Service) issueSession(w http.ResponseWriter, r *http.Request, userID string) error {
	old := s.sessionToken(r)
	if old != "" {
		if err := s.Store.Revoke(r.Context(), old); err != nil {
			return err
		}
	}
	token, session, err := s.Store.NewSession(r.Context(), userID)
	if err != nil {
		return err
	}
	s.setCookie(w, sessionCookie, token, session.ExpiresAt)
	return nil
}

func (s *Service) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /auth/config", s.ConfigHandler)
	mux.HandleFunc("GET /auth/google/start", s.GoogleStart)
	mux.HandleFunc("GET /auth/google/callback", s.GoogleCallback)
	mux.HandleFunc("POST /auth/dev/login", s.DevLogin)
	mux.HandleFunc("GET /auth/me", s.Me)
	mux.HandleFunc("POST /auth/logout", s.Logout)
	mux.HandleFunc("GET /auth/users", s.ListUsers)
	mux.HandleFunc("PATCH /auth/users/{id}", s.SetUserStatus)
	mux.HandleFunc("GET /auth/access-request", s.GetMyAccessRequest)
	mux.HandleFunc("POST /auth/access-request", s.CreateAccessRequest)
	mux.HandleFunc("DELETE /auth/access-request", s.WithdrawAccessRequest)
	mux.HandleFunc("GET /auth/access-requests", s.ListAccessRequests)
	mux.HandleFunc("POST /auth/access-requests/{id}/decision", s.DecideAccessRequest)
}

func noStore(w http.ResponseWriter) { w.Header().Set("Cache-Control", "no-store") }
func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

func (s *Service) ConfigHandler(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	writeJSON(w, map[string]string{"mode": s.Config.Mode})
}

func (s *Service) GoogleStart(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	if s.Config.Mode != "google" {
		http.NotFound(w, r)
		return
	}
	state, err := randomToken()
	if err != nil {
		http.Error(w, "Login unavailable", 500)
		return
	}
	browser, err := randomToken()
	if err != nil {
		http.Error(w, "Login unavailable", 500)
		return
	}
	nonce, err := randomToken()
	if err != nil {
		http.Error(w, "Login unavailable", 500)
		return
	}
	verifier := oauth2.GenerateVerifier()
	expiry := time.Now().Add(loginLifetime)
	err = s.Store.DB.CreateAuthLogin(r.Context(), LoginTransaction{Hash: digest(state), Browser: digest(browser), Nonce: nonce, Verifier: verifier, ExpiresAt: expiry})
	if err != nil {
		http.Error(w, "Login unavailable", 503)
		return
	}
	s.setCookie(w, loginCookie, browser, expiry)
	http.Redirect(w, r, s.OAuth.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier), oidc.Nonce(nonce)), http.StatusFound)
}

func (s *Service) GoogleCallback(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	w.Header().Set("Referrer-Policy", "no-referrer")
	if s.Config.Mode != "google" {
		http.NotFound(w, r)
		return
	}
	s.clearCookie(w, loginCookie)
	if r.URL.Query().Get("error") != "" {
		http.Redirect(w, r, "/login?error=cancelled", http.StatusFound)
		return
	}
	state, code := r.URL.Query().Get("state"), r.URL.Query().Get("code")
	browserCookie, err := r.Cookie(s.cookieName(loginCookie))
	if state == "" || code == "" || err != nil || browserCookie.Value == "" {
		http.Error(w, "Invalid login", 400)
		return
	}
	transaction, err := s.Store.DB.ConsumeAuthLogin(r.Context(), digest(state), digest(browserCookie.Value), time.Now().UTC())
	if err != nil {
		http.Error(w, "Invalid or expired login", 400)
		return
	}
	token, err := s.OAuth.Exchange(r.Context(), code, oauth2.VerifierOption(transaction.Verifier))
	if err != nil {
		http.Error(w, "Google login failed", 401)
		return
	}
	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok {
		http.Error(w, "Missing identity", 401)
		return
	}
	idToken, err := s.Verifier.Verify(r.Context(), rawIDToken)
	if err != nil || idToken.Nonce != transaction.Nonce {
		http.Error(w, "Invalid identity", 401)
		return
	}
	var claims struct {
		Issuer        string          `json:"iss"`
		Subject       string          `json:"sub"`
		Email         string          `json:"email"`
		EmailVerified json.RawMessage `json:"email_verified"`
		Name          string          `json:"name"`
	}
	if err = idToken.Claims(&claims); err != nil || claims.Subject == "" || claims.Issuer == "" || claims.Email == "" || !verifiedEmail(claims.EmailVerified) {
		http.Error(w, "Unverified identity", 401)
		return
	}
	user, err := s.Store.UpsertGoogleUser(r.Context(), claims.Issuer, claims.Subject, claims.Email, claims.Name)
	if err != nil {
		http.Error(w, "Login unavailable", 503)
		return
	}
	if user.Status == "disabled" {
		http.Redirect(w, r, "/login?error=disabled", http.StatusFound)
		return
	}
	if err = s.issueSession(w, r, user.ID); err != nil {
		http.Error(w, "Login unavailable", 503)
		return
	}
	destination := "/pending"
	if user.Status == "active" {
		destination = "/games"
	}
	http.Redirect(w, r, destination, http.StatusFound)
}

func verifiedEmail(raw json.RawMessage) bool {
	var verified bool
	if json.Unmarshal(raw, &verified) == nil {
		return verified
	}
	var text string
	return json.Unmarshal(raw, &text) == nil && text == "true"
}

func (s *Service) DevLogin(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	if s.Config.Mode != "dev" {
		http.NotFound(w, r)
		return
	}
	if !s.sameOrigin(r) {
		http.Error(w, "Forbidden", 403)
		return
	}
	var input struct {
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&input) != nil {
		http.Error(w, "Invalid request", 400)
		return
	}
	if subtle.ConstantTimeCompare([]byte(input.Password), []byte(s.Config.DevPassword)) != 1 {
		http.Error(w, "Unauthorized", 401)
		return
	}
	role := input.Role
	if role == "" {
		role = RoleOwner
	}
	if role != RoleOwner && role != RoleAdmin && role != RoleHost {
		http.Error(w, "Invalid role", 400)
		return
	}
	user, err := s.Store.EnsureDevUser(r.Context(), role)
	if err != nil {
		http.Error(w, "Login unavailable", 503)
		return
	}
	if err := s.issueSession(w, r, user.ID); err != nil {
		http.Error(w, "Login unavailable", 503)
		return
	}
	writeJSON(w, map[string]any{"user": user})
}

func (s *Service) Me(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	session, user, err := s.Current(r)
	if errors.Is(err, ErrNoSession) {
		http.Error(w, "Unauthorized", 401)
		return
	}
	if err != nil {
		http.Error(w, "Session unavailable", 503)
		return
	}
	resp := map[string]any{"user": user, "expiresAt": session.ExpiresAt, "csrfToken": session.CSRF}
	if HasRole(user.Role, RoleOwner) && s.Store.DB != nil {
		if count, countErr := s.Store.DB.PendingAccessRequestCount(r.Context()); countErr == nil {
			resp["pendingAccessRequests"] = count
		}
	}
	writeJSON(w, resp)
}

func (s *Service) Logout(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	session, _, err := s.Current(r)
	if errors.Is(err, ErrNoSession) {
		http.Error(w, "Unauthorized", 401)
		return
	}
	if err != nil {
		http.Error(w, "Session unavailable", 503)
		return
	}
	if !s.sameOrigin(r) || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-CSRF-Token")), []byte(session.CSRF)) != 1 {
		http.Error(w, "Forbidden", 403)
		return
	}
	if err := s.Store.Revoke(r.Context(), s.sessionToken(r)); err != nil {
		http.Error(w, "Logout unavailable", 503)
		return
	}
	s.clearCookie(w, sessionCookie)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) ListUsers(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	if _, _, ok := s.AuthorizeRole(w, r, RoleOwner); !ok {
		return
	}
	page := 0
	if value := r.URL.Query().Get("page"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 0 {
			http.Error(w, "Invalid page", 400)
			return
		}
		page = parsed
	}
	if page > 10000 {
		http.Error(w, "Invalid page", 400)
		return
	}
	users, err := s.Store.DB.AuthUsers(r.Context(), page*50, 51)
	if err != nil {
		http.Error(w, "Users unavailable", 503)
		return
	}
	end := 50
	if end > len(users) {
		end = len(users)
	}
	writeJSON(w, map[string]any{"users": users[:end], "page": page, "hasMore": end < len(users)})
}

func (s *Service) SetUserStatus(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	_, actor, ok := s.AuthorizeRole(w, r, RoleOwner)
	if !ok {
		return
	}
	var input struct {
		Status *string `json:"status"`
		Role   *string `json:"role"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&input) != nil {
		http.Error(w, "Invalid request", 400)
		return
	}
	if input.Status == nil && input.Role == nil {
		http.Error(w, "Status or role required", 400)
		return
	}
	if input.Status != nil && *input.Status != "active" && *input.Status != "disabled" {
		http.Error(w, "Invalid status", 400)
		return
	}
	if input.Role != nil && !ValidAssignableRole(*input.Role) {
		http.Error(w, "Invalid role", 400)
		return
	}
	status, role := "", ""
	if input.Status != nil {
		status = *input.Status
	}
	if input.Role != nil {
		role = *input.Role
	}
	id := r.PathValue("id")
	err := s.Store.DB.UpdateAuthUser(r.Context(), actor.ID, id, status, role)
	if errors.Is(err, postgres.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if errors.Is(err, postgres.ErrForbidden) {
		http.Error(w, "Owner status requires server administration", http.StatusForbidden)
		return
	}
	if err != nil {
		http.Error(w, "Users unavailable", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) allowAccessRequestSubmission(userID string) bool {
	const maxPerHour = 5
	now := time.Now()
	cutoff := now.Add(-time.Hour)

	s.reqLimitMu.Lock()
	defer s.reqLimitMu.Unlock()
	if s.reqTimes == nil {
		s.reqTimes = make(map[string][]time.Time)
	}
	prev := s.reqTimes[userID]
	kept := prev[:0]
	for _, ts := range prev {
		if ts.After(cutoff) {
			kept = append(kept, ts)
		}
	}
	if len(kept) >= maxPerHour {
		s.reqTimes[userID] = kept
		return false
	}
	s.reqTimes[userID] = append(kept, now)
	return true
}

func (s *Service) GetMyAccessRequest(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	_, actor, ok := s.AuthorizeRole(w, r, RoleHost)
	if !ok {
		return
	}
	req, err := s.Store.DB.LatestAccessRequestForUser(r.Context(), actor.ID)
	if errors.Is(err, postgres.ErrNotFound) {
		writeJSON(w, map[string]any{"request": nil})
		return
	}
	if err != nil {
		http.Error(w, "Access request unavailable", http.StatusServiceUnavailable)
		return
	}
	writeJSON(w, map[string]any{"request": req})
}

func (s *Service) CreateAccessRequest(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	_, actor, ok := s.AuthorizeRole(w, r, RoleHost)
	if !ok {
		return
	}
	if HasRole(actor.Role, RoleAdmin) {
		http.Error(w, "Already have admin access", http.StatusConflict)
		return
	}
	var input struct {
		Organization string `json:"organization"`
		Message      string `json:"message"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&input) != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}
	org := strings.TrimSpace(input.Organization)
	msg := strings.TrimSpace(input.Message)
	if msg == "" {
		http.Error(w, "Message is required", http.StatusBadRequest)
		return
	}
	if utf8.RuneCountInString(msg) > 1000 {
		http.Error(w, "Message is too long", http.StatusBadRequest)
		return
	}
	if utf8.RuneCountInString(org) > 200 {
		http.Error(w, "Organization is too long", http.StatusBadRequest)
		return
	}
	if !s.allowAccessRequestSubmission(actor.ID) {
		http.Error(w, "Too many requests, please try again later", http.StatusTooManyRequests)
		return
	}
	created, err := s.Store.DB.CreateAccessRequest(r.Context(), actor.ID, org, msg)
	if errors.Is(err, postgres.ErrConflict) {
		http.Error(w, "An access request is already pending", http.StatusConflict)
		return
	}
	if errors.Is(err, postgres.ErrForbidden) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	if err != nil {
		http.Error(w, "Access request unavailable", http.StatusServiceUnavailable)
		return
	}
	s.notifyAccessRequestWebhook(created)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]any{"request": created})
}

func (s *Service) WithdrawAccessRequest(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	_, actor, ok := s.AuthorizeRole(w, r, RoleHost)
	if !ok {
		return
	}
	err := s.Store.DB.WithdrawPendingAccessRequest(r.Context(), actor.ID)
	if errors.Is(err, postgres.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "Access request unavailable", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) ListAccessRequests(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	if _, _, ok := s.AuthorizeRole(w, r, RoleOwner); !ok {
		return
	}
	statusFilter := r.URL.Query().Get("status")
	if statusFilter != "" && statusFilter != "all" && statusFilter != "pending" && statusFilter != "approved" && statusFilter != "denied" {
		http.Error(w, "Invalid status filter", http.StatusBadRequest)
		return
	}
	requests, pendingCount, err := s.Store.DB.ListAccessRequests(r.Context(), statusFilter, 100)
	if err != nil {
		http.Error(w, "Access requests unavailable", http.StatusServiceUnavailable)
		return
	}
	writeJSON(w, map[string]any{"requests": requests, "pendingCount": pendingCount})
}

func (s *Service) DecideAccessRequest(w http.ResponseWriter, r *http.Request) {
	noStore(w)
	_, actor, ok := s.AuthorizeRole(w, r, RoleOwner)
	if !ok {
		return
	}
	var input struct {
		Decision   string `json:"decision"`
		ReviewNote string `json:"reviewNote"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&input) != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}
	if input.Decision != "approved" && input.Decision != "denied" {
		http.Error(w, "Decision must be approved or denied", http.StatusBadRequest)
		return
	}
	note := strings.TrimSpace(input.ReviewNote)
	if utf8.RuneCountInString(note) > 500 {
		http.Error(w, "Review note is too long", http.StatusBadRequest)
		return
	}
	id := r.PathValue("id")
	updated, err := s.Store.DB.DecideAccessRequest(r.Context(), actor.ID, id, input.Decision, note)
	if errors.Is(err, postgres.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if errors.Is(err, postgres.ErrConflict) {
		http.Error(w, "Access request has already been decided", http.StatusConflict)
		return
	}
	if errors.Is(err, postgres.ErrForbidden) {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	if err != nil {
		http.Error(w, "Access requests unavailable", http.StatusServiceUnavailable)
		return
	}
	writeJSON(w, map[string]any{"request": updated})
}
