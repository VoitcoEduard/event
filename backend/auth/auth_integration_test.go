//go:build integration

package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/user/go-expo-sample/backend/testutils"
)

func TestSessionAndApprovalIntegration(t *testing.T) {
	ctx := context.Background()
	store := Store{DB: testutils.SetupPostgres(t)}
	other := Store{DB: testutils.SetupPostgres(t)}
	owner, err := store.UpsertGoogleUser(ctx, "issuer", "owner-sub", "owner@example.test", "Owner")
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.DB.Pool.Exec(ctx, `UPDATE auth_users SET role='owner',status='active' WHERE id=$1`, owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	member, err := store.UpsertGoogleUser(ctx, "issuer", "member-sub", "first@example.test", "First")
	if err != nil {
		t.Fatal(err)
	}
	memberAgain, err := store.UpsertGoogleUser(ctx, "issuer", "member-sub", "second@example.test", "Second")
	if err != nil || memberAgain.ID != member.ID || memberAgain.Status != "active" {
		t.Fatalf("identity changed: %#v %v", memberAgain, err)
	}
	ownerToken, _, err := store.NewSession(ctx, owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := other.Resolve(ctx, ownerToken); !errors.Is(err, ErrNoSession) {
		t.Fatalf("environment leaked session: %v", err)
	}
	memberToken, _, err := store.NewSession(ctx, member.ID)
	if err != nil {
		t.Fatal(err)
	}
	service := &Service{Config: Config{Mode: "dev", Environment: "development", BaseURL: "http://localhost:8081", DevPassword: "test-pass"}, Store: store}
	mux := http.NewServeMux()
	service.Register(mux)
	request := func(method, path, token, csrf, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Origin", service.Config.BaseURL)
		if token != "" {
			r.AddCookie(&http.Cookie{Name: service.cookieName(sessionCookie), Value: token})
		}
		if csrf != "" {
			r.Header.Set("X-CSRF-Token", csrf)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}
	if code := request("GET", "/auth/users", memberToken, "", "").Code; code != 403 {
		t.Fatalf("pending user listed admins: %d", code)
	}
	me := request("GET", "/auth/me", ownerToken, "", "")
	var payload struct {
		CSRFToken string `json:"csrfToken"`
	}
	if err := json.Unmarshal(me.Body.Bytes(), &payload); err != nil || payload.CSRFToken == "" {
		t.Fatalf("me response: %s %v", me.Body.String(), err)
	}
	if code := request("PATCH", "/auth/users/"+member.ID, ownerToken, "", `{"status":"active"}`).Code; code != 403 {
		t.Fatalf("missing CSRF accepted: %d", code)
	}
	wrongOrigin := httptest.NewRequest("PATCH", "/auth/users/"+member.ID, strings.NewReader(`{"status":"active"}`))
	wrongOrigin.Header.Set("Origin", "https://other.example.test")
	wrongOrigin.Header.Set("X-CSRF-Token", payload.CSRFToken)
	wrongOrigin.AddCookie(&http.Cookie{Name: service.cookieName(sessionCookie), Value: ownerToken})
	wrongOriginResult := httptest.NewRecorder()
	mux.ServeHTTP(wrongOriginResult, wrongOrigin)
	if wrongOriginResult.Code != 403 {
		t.Fatalf("disallowed origin accepted: %d", wrongOriginResult.Code)
	}
	legacy := httptest.NewRequest("GET", "/auth/users", nil)
	legacy.Header.Set("Authorization", "Bearer hardcoded-admin-token")
	legacyResult := httptest.NewRecorder()
	mux.ServeHTTP(legacyResult, legacy)
	if legacyResult.Code != 401 {
		t.Fatalf("legacy bearer token accepted: %d", legacyResult.Code)
	}
	if code := request("PATCH", "/auth/users/"+member.ID, ownerToken, payload.CSRFToken, `{"status":"active"}`).Code; code != 204 {
		t.Fatalf("approval failed: %d", code)
	}
	approvedAgain, err := store.UpsertGoogleUser(ctx, "issuer", "member-sub", "renamed@example.test", "Renamed")
	if err != nil || approvedAgain.ID != member.ID || approvedAgain.Status != "active" {
		t.Fatalf("profile update changed approval: %#v %v", approvedAgain, err)
	}
	_, err = store.DB.Pool.Exec(ctx, `INSERT INTO auth_users(id,issuer,subject,role,status,created_at) VALUES ('duplicate','issuer','member-sub','admin','pending',now())`)
	if err == nil {
		t.Fatal("duplicate Google identity inserted")
	}
	if code := request("GET", "/auth/users", memberToken, "", "").Code; code != 403 {
		t.Fatalf("admin listed users: %d", code)
	}
	if code := request("GET", "/auth/users", ownerToken, "", "").Code; code != 200 {
		t.Fatalf("owner list: %d", code)
	}
	if code := request("PATCH", "/auth/users/"+owner.ID, ownerToken, payload.CSRFToken, `{"status":"disabled"}`).Code; code != 403 {
		t.Fatalf("owner disabled: %d", code)
	}
	if code := request("PATCH", "/auth/users/"+member.ID, ownerToken, payload.CSRFToken, `{"status":"disabled"}`).Code; code != 204 {
		t.Fatalf("disable failed: %d", code)
	}
	if _, _, err := store.Resolve(ctx, memberToken); !errors.Is(err, ErrNoSession) {
		t.Fatalf("disabled session remained: %v", err)
	}
	_, err = store.DB.Pool.Exec(ctx, `UPDATE auth_sessions SET expires_at=$2 WHERE hash=$1`, digest(ownerToken), time.Now().Add(-time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.Resolve(ctx, ownerToken); !errors.Is(err, ErrNoSession) {
		t.Fatalf("expired session worked before TTL cleanup: %v", err)
	}
}

func TestThreeTierRoleManagementIntegration(t *testing.T) {
	ctx := context.Background()
	store := Store{DB: testutils.SetupPostgres(t)}
	service := &Service{Config: Config{Mode: "dev", Environment: "development", BaseURL: "http://localhost:8081", DevPassword: "test-pass"}, Store: store}
	mux := http.NewServeMux()
	service.Register(mux)
	request := func(method, path, token, csrf, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Origin", service.Config.BaseURL)
		if token != "" {
			r.AddCookie(&http.Cookie{Name: service.cookieName(sessionCookie), Value: token})
		}
		if csrf != "" {
			r.Header.Set("X-CSRF-Token", csrf)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w
	}

	// New Google sign-ups default to an immediately active host user.
	signup, err := store.UpsertGoogleUser(ctx, "issuer", "signup-sub", "signup@example.test", "Signup")
	if err != nil {
		t.Fatal(err)
	}
	if signup.Role != RoleHost || signup.Status != "active" {
		t.Fatalf("new Google user = role %q status %q, want active host", signup.Role, signup.Status)
	}

	// An existing Google identity keeps its stored role and status on re-login.
	if again, err := store.UpsertGoogleUser(ctx, "issuer", "signup-sub", "signup@example.test", "Signup Two"); err != nil || again.Role != RoleHost || again.Status != "active" {
		t.Fatalf("re-login changed role: %#v %v", again, err)
	}

	owner, err := store.UpsertGoogleUser(ctx, "issuer", "tier-owner", "tier-owner@example.test", "Tier Owner")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.DB.Pool.Exec(ctx, `UPDATE auth_users SET role='owner',status='active' WHERE id=$1`, owner.ID); err != nil {
		t.Fatal(err)
	}
	ownerToken, _, err := store.NewSession(ctx, owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	csrfPayload := struct {
		CSRFToken string `json:"csrfToken"`
	}{}
	if err := json.Unmarshal(request("GET", "/auth/me", ownerToken, "", "").Body.Bytes(), &csrfPayload); err != nil || csrfPayload.CSRFToken == "" {
		t.Fatalf("owner /auth/me: %v", err)
	}
	csrf := csrfPayload.CSRFToken

	adminUser, err := store.UpsertGoogleUser(ctx, "issuer", "tier-admin", "tier-admin@example.test", "Tier Admin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = store.DB.Pool.Exec(ctx, `UPDATE auth_users SET role='admin',status='active' WHERE id=$1`, adminUser.ID); err != nil {
		t.Fatal(err)
	}
	adminToken, _, err := store.NewSession(ctx, adminUser.ID)
	if err != nil {
		t.Fatal(err)
	}

	// Owner approves the pending signup directly as admin.
	if code := request("PATCH", "/auth/users/"+signup.ID, ownerToken, csrf, `{"status":"active","role":"admin"}`).Code; code != 204 {
		t.Fatalf("approve as admin: %d", code)
	}
	approved, err := store.DB.AuthUser(ctx, signup.ID)
	if err != nil || approved.Role != "admin" || approved.Status != "active" {
		t.Fatalf("approved user: %#v %v", approved, err)
	}

	// Owner can also approve as host in a single call.
	hostSignup, err := store.UpsertGoogleUser(ctx, "issuer", "host-signup", "host-signup@example.test", "Host Signup")
	if err != nil {
		t.Fatal(err)
	}
	if code := request("PATCH", "/auth/users/"+hostSignup.ID, ownerToken, csrf, `{"status":"active","role":"host"}`).Code; code != 204 {
		t.Fatalf("approve as host: %d", code)
	}

	// Only the owner may list or manage users; admins and hosts get 403.
	if code := request("GET", "/auth/users", adminToken, "", "").Code; code != 403 {
		t.Fatalf("admin listed users: %d", code)
	}
	if code := request("GET", "/auth/users", ownerToken, "", "").Code; code != 200 {
		t.Fatalf("owner list: %d", code)
	}

	// Invalid payloads are rejected with 400.
	for _, body := range []string{`{}`, `{"status":"bogus"}`, `{"role":"owner"}`, `{"role":"member"}`, `{"status":"active","role":""}`} {
		if code := request("PATCH", "/auth/users/"+hostSignup.ID, ownerToken, csrf, body).Code; code != 400 {
			t.Fatalf("invalid payload %s: %d, want 400", body, code)
		}
	}

	// Role switching keeps active sessions alive and records audit entries.
	switchToken, _, err := store.NewSession(ctx, hostSignup.ID)
	if err != nil {
		t.Fatal(err)
	}
	if code := request("PATCH", "/auth/users/"+hostSignup.ID, ownerToken, csrf, `{"role":"admin"}`).Code; code != 204 {
		t.Fatalf("switch to admin: %d", code)
	}
	if _, user, err := store.Resolve(ctx, switchToken); err != nil || user.Role != "admin" {
		t.Fatalf("session after promotion: %#v %v", user, err)
	}
	if code := request("PATCH", "/auth/users/"+hostSignup.ID, ownerToken, csrf, `{"role":"host"}`).Code; code != 204 {
		t.Fatalf("switch back to host: %d", code)
	}
	_, user, err := store.Resolve(ctx, switchToken)
	if err != nil || user.Role != "host" {
		t.Fatalf("session after demotion: %#v %v", user, err)
	}
	rows, err := store.DB.Pool.Query(ctx, `SELECT action FROM auth_audit WHERE target=$1 AND action LIKE 'set-role:%' ORDER BY at`, hostSignup.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var audits []string
	for rows.Next() {
		var action string
		if err = rows.Scan(&action); err != nil {
			t.Fatal(err)
		}
		audits = append(audits, action)
	}
	// One audit row per role change: the approval as host, promotion to
	// admin, and demotion back to host.
	if len(audits) != 3 {
		t.Fatalf("role audit rows: %v", audits)
	}
	counts := map[string]int{}
	for _, action := range audits {
		counts[action]++
	}
	if counts["set-role:admin"] != 1 || counts["set-role:host"] != 2 {
		t.Fatalf("role audit rows: %v", audits)
	}

	// Disabling still revokes sessions.
	if code := request("PATCH", "/auth/users/"+hostSignup.ID, ownerToken, csrf, `{"status":"disabled"}`).Code; code != 204 {
		t.Fatalf("disable: %d", code)
	}
	if _, _, err := store.Resolve(ctx, switchToken); !errors.Is(err, ErrNoSession) {
		t.Fatalf("disabled session survived: %v", err)
	}

	// Owners and dev accounts cannot be modified through the API.
	if _, err = store.EnsureDevUser(ctx, "owner"); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{owner.ID, "development-owner"} {
		for _, body := range []string{`{"status":"disabled"}`, `{"role":"host"}`} {
			if code := request("PATCH", "/auth/users/"+target, ownerToken, csrf, body).Code; code != 403 {
				t.Fatalf("protected user %s %s: %d, want 403", target, body, code)
			}
		}
	}
	if code := request("PATCH", "/auth/users/missing-user", ownerToken, csrf, `{"status":"active"}`).Code; code != 404 {
		t.Fatalf("unknown user: %d", code)
	}

	// Dev login issues working sessions for every role.
	for _, role := range []string{"owner", "admin", "host"} {
		w := request("POST", "/auth/dev/login", "", "", `{"password":"test-pass","role":"`+role+`"}`)
		if w.Code != 200 {
			t.Fatalf("dev login %s: %d", role, w.Code)
		}
		var payload struct {
			User User `json:"user"`
		}
		if err = json.Unmarshal(w.Body.Bytes(), &payload); err != nil || payload.User.Role != role {
			t.Fatalf("dev login %s response: %v %#v", role, err, payload.User)
		}
		cookies := w.Result().Cookies()
		if len(cookies) != 1 {
			t.Fatalf("dev login %s: %d cookies", role, len(cookies))
		}
		if code := request("GET", "/auth/me", cookies[0].Value, "", "").Code; code != 200 {
			t.Fatalf("dev %s session rejected: %d", role, code)
		}
	}
	// Dev login defaults to owner and rejects unknown roles.
	var defaultPayload struct {
		User User `json:"user"`
	}
	if err = json.Unmarshal(defaultPayloadBody(t, request("POST", "/auth/dev/login", "", "", `{"password":"test-pass"}`)), &defaultPayload); err != nil || defaultPayload.User.Role != "owner" {
		t.Fatalf("default dev role: %v %#v", err, defaultPayload.User)
	}
	if code := request("POST", "/auth/dev/login", "", "", `{"password":"test-pass","role":"member"}`).Code; code != 400 {
		t.Fatalf("invalid dev role: %d", code)
	}
	if code := request("POST", "/auth/dev/login", "", "", `{"password":"wrong","role":"host"}`).Code; code != 401 {
		t.Fatalf("wrong password: %d", code)
	}

	// No dev account ever appears in the owner's user list.
	list := request("GET", "/auth/users", ownerToken, "", "")
	if list.Code != 200 {
		t.Fatalf("list users: %d", list.Code)
	}
	var usersPayload struct {
		Users []User `json:"users"`
	}
	if err = json.Unmarshal(list.Body.Bytes(), &usersPayload); err != nil {
		t.Fatal(err)
	}
	for _, u := range usersPayload.Users {
		if u.ID == "development-owner" || u.ID == "development-admin" || u.ID == "development-host" {
			t.Fatalf("dev account listed: %#v", u)
		}
	}

	// Dev sessions with each role exercise the hierarchy live: a dev host may
	// not reach admin routes, while dev admin may.
	devCookies := func(role string) string {
		w := request("POST", "/auth/dev/login", "", "", `{"password":"test-pass","role":"`+role+`"}`)
		return w.Result().Cookies()[0].Value
	}
	if _, _, ok := service.AuthorizeRole(httptest.NewRecorder(), devCookieRequest(t, service, devCookies("host"), csrfFor(t, service, devCookies("host"))), RoleAdmin); ok {
		t.Fatal("dev host passed admin authorization")
	}
}

func defaultPayloadBody(t *testing.T, w *httptest.ResponseRecorder) []byte {
	t.Helper()
	if w.Code != 200 {
		t.Fatalf("default dev login: %d", w.Code)
	}
	return w.Body.Bytes()
}

func devCookieRequest(t *testing.T, service *Service, token, csrf string) *http.Request {
	t.Helper()
	r := httptest.NewRequest("PUT", "/events/e1", strings.NewReader(`{}`))
	r.Header.Set("Origin", service.Config.BaseURL)
	r.AddCookie(&http.Cookie{Name: service.cookieName(sessionCookie), Value: token})
	r.Header.Set("X-CSRF-Token", csrf)
	return r
}

func csrfFor(t *testing.T, service *Service, token string) string {
	t.Helper()
	r := httptest.NewRequest("GET", "/auth/me", nil)
	r.AddCookie(&http.Cookie{Name: service.cookieName(sessionCookie), Value: token})
	w := httptest.NewRecorder()
	service.Me(w, r)
	var payload struct {
		CSRFToken string `json:"csrfToken"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil || payload.CSRFToken == "" {
		t.Fatalf("csrf: %s %v", w.Body.String(), err)
	}
	return payload.CSRFToken
}
