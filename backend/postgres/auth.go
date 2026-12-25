package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
)

var ErrForbidden = errors.New("operation forbidden")

type AuthUser struct {
	ID        string    `json:"id"`
	Issuer    string    `json:"-"`
	Subject   string    `json:"-"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}

type AccessRequest struct {
	ID            string     `json:"id"`
	UserID        string     `json:"userId"`
	UserEmail     string     `json:"userEmail,omitempty"`
	UserName      string     `json:"userName,omitempty"`
	UserRole      string     `json:"userRole,omitempty"`
	UserStatus    string     `json:"userStatus,omitempty"`
	RequestedRole string     `json:"requestedRole"`
	Status        string     `json:"status"`
	Organization  string     `json:"organization"`
	Message       string     `json:"message"`
	ReviewNote    string     `json:"reviewNote,omitempty"`
	ReviewedBy    string     `json:"reviewedBy,omitempty"`
	CreatedAt     time.Time  `json:"createdAt"`
	ReviewedAt    *time.Time `json:"reviewedAt,omitempty"`
}
type AuthSession struct {
	Hash      string
	UserID    string
	CSRF      string
	ExpiresAt time.Time
}
type AuthLogin struct {
	Hash      string
	Browser   string
	Nonce     string
	Verifier  string
	ExpiresAt time.Time
}

const userColumns = `id,issuer,subject,email,name,role,status,created_at`

func scanUser(row scanner) (AuthUser, error) {
	var u AuthUser
	err := row.Scan(&u.ID, &u.Issuer, &u.Subject, &u.Email, &u.Name, &u.Role, &u.Status, &u.CreatedAt)
	return u, translate(err)
}
func (s *Store) UpsertGoogleUser(ctx context.Context, issuer, subject, email, name string) (AuthUser, error) {
	return scanUser(s.Pool.QueryRow(ctx, `INSERT INTO auth_users(id,issuer,subject,email,name,role,status,created_at) VALUES ($1,$2,$3,$4,$5,'host','active',now()) ON CONFLICT(issuer,subject) DO UPDATE SET email=excluded.email,name=excluded.name RETURNING `+userColumns, uuid.NewString(), issuer, subject, email, name))
}
func (s *Store) EnsureDevUser(ctx context.Context, role string) (AuthUser, error) {
	switch role {
	case "owner", "admin", "host":
	default:
		return AuthUser{}, errors.New("invalid dev role")
	}
	name := "Development " + role
	return scanUser(s.Pool.QueryRow(ctx, `INSERT INTO auth_users(id,issuer,subject,email,name,role,status,created_at) VALUES ($1,'development',$2,'',$3,$4,'active',now()) ON CONFLICT(issuer,subject) DO UPDATE SET email='',name=$3,role=$4,status='active' RETURNING `+userColumns, "development-"+role, role, name, role))
}
func (s *Store) CreateAuthSession(ctx context.Context, v AuthSession) error {
	_, err := s.Pool.Exec(ctx, `INSERT INTO auth_sessions(hash,user_id,csrf,expires_at) VALUES($1,$2,$3,$4)`, v.Hash, v.UserID, v.CSRF, v.ExpiresAt)
	return translate(err)
}
func (s *Store) ResolveAuthSession(ctx context.Context, hash string, now time.Time) (AuthSession, AuthUser, error) {
	var session AuthSession
	var user AuthUser
	err := s.Pool.QueryRow(ctx, `SELECT s.hash,s.user_id,s.csrf,s.expires_at,u.id,u.issuer,u.subject,u.email,u.name,u.role,u.status,u.created_at FROM auth_sessions s JOIN auth_users u ON u.id=s.user_id WHERE s.hash=$1 AND s.expires_at>$2`, hash, now).Scan(&session.Hash, &session.UserID, &session.CSRF, &session.ExpiresAt, &user.ID, &user.Issuer, &user.Subject, &user.Email, &user.Name, &user.Role, &user.Status, &user.CreatedAt)
	return session, user, translate(err)
}
func (s *Store) DeleteAuthSession(ctx context.Context, hash string) error {
	_, err := s.Pool.Exec(ctx, `DELETE FROM auth_sessions WHERE hash=$1`, hash)
	return translate(err)
}
func (s *Store) CreateAuthLogin(ctx context.Context, v AuthLogin) error {
	_, err := s.Pool.Exec(ctx, `INSERT INTO auth_logins(hash,browser,nonce,verifier,expires_at) VALUES ($1,$2,$3,$4,$5)`, v.Hash, v.Browser, v.Nonce, v.Verifier, v.ExpiresAt)
	return translate(err)
}
func (s *Store) ConsumeAuthLogin(ctx context.Context, hash, browser string, now time.Time) (AuthLogin, error) {
	var v AuthLogin
	err := s.Pool.QueryRow(ctx, `DELETE FROM auth_logins WHERE hash=$1 AND browser=$2 AND expires_at>$3 RETURNING hash,browser,nonce,verifier,expires_at`, hash, browser, now).Scan(&v.Hash, &v.Browser, &v.Nonce, &v.Verifier, &v.ExpiresAt)
	return v, translate(err)
}
func (s *Store) AuthUsers(ctx context.Context, offset, limit int) ([]AuthUser, error) {
	rows, err := s.Pool.Query(ctx, `SELECT `+userColumns+` FROM auth_users WHERE issuer<>'development' ORDER BY created_at,id OFFSET $1 LIMIT $2`, offset, limit)
	if err != nil {
		return nil, translate(err)
	}
	defer rows.Close()
	out := []AuthUser{}
	for rows.Next() {
		v, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
func (s *Store) AuthUser(ctx context.Context, id string) (AuthUser, error) {
	return scanUser(s.Pool.QueryRow(ctx, `SELECT `+userColumns+` FROM auth_users WHERE id=$1`, id))
}
func (s *Store) UpdateAuthUser(ctx context.Context, actor, id, status, role string) error {
	if status != "" && status != "active" && status != "disabled" {
		return errors.New("invalid user status")
	}
	if role != "" && role != "host" && role != "admin" {
		return errors.New("invalid user role")
	}
	if status == "" && role == "" {
		return errors.New("status or role required")
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	u, err := scanUser(tx.QueryRow(ctx, `SELECT `+userColumns+` FROM auth_users WHERE id=$1 FOR UPDATE`, id))
	if err != nil {
		return err
	}
	if u.Role == "owner" || u.Issuer == "development" {
		return ErrForbidden
	}
	if status != "" {
		if _, err = tx.Exec(ctx, `UPDATE auth_users SET status=$2 WHERE id=$1`, id, status); err != nil {
			return translate(err)
		}
	}
	if role != "" {
		if _, err = tx.Exec(ctx, `UPDATE auth_users SET role=$2 WHERE id=$1`, id, role); err != nil {
			return translate(err)
		}
	}
	// Role changes keep sessions alive: every request re-checks auth_users
	// live, so a promoted or demoted session picks up its new role at once.
	if status == "disabled" {
		if _, err = tx.Exec(ctx, `DELETE FROM auth_sessions WHERE user_id=$1`, id); err != nil {
			return translate(err)
		}
	}
	if status != "" {
		if _, err = tx.Exec(ctx, `INSERT INTO auth_audit(actor,target,action,at) VALUES ($1,$2,$3,now())`, actor, id, "set-status:"+status); err != nil {
			return translate(err)
		}
	}
	if role != "" {
		if _, err = tx.Exec(ctx, `INSERT INTO auth_audit(actor,target,action,at) VALUES ($1,$2,$3,now())`, actor, id, "set-role:"+role); err != nil {
			return translate(err)
		}
	}
	return translate(tx.Commit(ctx))
}

func (s *Store) SetAuthUserStatus(ctx context.Context, actor, id, status string) error {
	return s.UpdateAuthUser(ctx, actor, id, status, "")
}
func (s *Store) PromoteOwner(ctx context.Context, id string) (AuthUser, error) {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return AuthUser{}, err
	}
	defer tx.Rollback(ctx)
	u, err := scanUser(tx.QueryRow(ctx, `SELECT `+userColumns+` FROM auth_users WHERE id=$1 AND issuer<>'development' FOR UPDATE`, id))
	if err != nil {
		return AuthUser{}, err
	}
	if u.Role == "owner" && u.Status == "active" {
		return u, translate(tx.Commit(ctx))
	}
	if _, err = tx.Exec(ctx, `UPDATE auth_users SET role='owner',status='active' WHERE id=$1`, id); err != nil {
		return AuthUser{}, translate(err)
	}
	if _, err = tx.Exec(ctx, `DELETE FROM auth_sessions WHERE user_id=$1`, id); err != nil {
		return AuthUser{}, translate(err)
	}
	if _, err = tx.Exec(ctx, `INSERT INTO auth_audit(actor,target,action,at) VALUES ('server-cli',$1,'promote-owner',now())`, id); err != nil {
		return AuthUser{}, translate(err)
	}
	u.Role = "owner"
	u.Status = "active"
	return u, translate(tx.Commit(ctx))
}
func (s *Store) AuditAuthAction(ctx context.Context, actor, target, action string) error {
	_, err := s.Pool.Exec(ctx, `INSERT INTO auth_audit(actor,target,action,at) VALUES ($1,$2,$3,now())`, actor, target, action)
	return translate(err)
}
func (s *Store) CleanupAuth(ctx context.Context, now time.Time) error {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `DELETE FROM auth_sessions WHERE expires_at<=$1`, now); err != nil {
		return translate(err)
	}
	if _, err = tx.Exec(ctx, `DELETE FROM auth_logins WHERE expires_at<=$1`, now); err != nil {
		return translate(err)
	}
	return translate(tx.Commit(ctx))
}

func scanAccessRequest(row scanner) (AccessRequest, error) {
	var r AccessRequest
	var reviewedBy sql.NullString
	var reviewedAt sql.NullTime
	err := row.Scan(
		&r.ID, &r.UserID, &r.UserEmail, &r.UserName, &r.UserRole, &r.UserStatus,
		&r.RequestedRole, &r.Status, &r.Organization, &r.Message, &r.ReviewNote,
		&reviewedBy, &r.CreatedAt, &reviewedAt,
	)
	if reviewedBy.Valid {
		r.ReviewedBy = reviewedBy.String
	}
	if reviewedAt.Valid {
		t := reviewedAt.Time
		r.ReviewedAt = &t
	}
	return r, translate(err)
}

const accessRequestJoinSelect = `SELECT r.id::text,r.user_id,u.email,u.name,u.role,u.status,r.requested_role,r.status,r.organization,r.message,r.review_note,r.reviewed_by,r.created_at,r.reviewed_at FROM access_requests r JOIN auth_users u ON u.id=r.user_id`

func (s *Store) CreateAccessRequest(ctx context.Context, userID, organization, message string) (AccessRequest, error) {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return AccessRequest{}, err
	}
	defer tx.Rollback(ctx)

	u, err := scanUser(tx.QueryRow(ctx, `SELECT `+userColumns+` FROM auth_users WHERE id=$1 FOR UPDATE`, userID))
	if err != nil {
		return AccessRequest{}, err
	}
	if u.Status != "active" {
		return AccessRequest{}, ErrForbidden
	}
	if u.Role != "host" {
		return AccessRequest{}, ErrConflict
	}

	id := uuid.NewString()
	var createdAt time.Time
	err = tx.QueryRow(ctx,
		`INSERT INTO access_requests(id,user_id,requested_role,status,organization,message,created_at) VALUES ($1,$2,'admin','pending',$3,$4,now()) RETURNING created_at`,
		id, userID, organization, message,
	).Scan(&createdAt)
	if err != nil {
		return AccessRequest{}, translate(err)
	}
	if _, err = tx.Exec(ctx, `INSERT INTO auth_audit(actor,target,action,at) VALUES ($1,$2,'access-request:created',now())`, userID, id); err != nil {
		return AccessRequest{}, translate(err)
	}
	if err = tx.Commit(ctx); err != nil {
		return AccessRequest{}, translate(err)
	}
	return AccessRequest{
		ID:            id,
		UserID:        u.ID,
		UserEmail:     u.Email,
		UserName:      u.Name,
		UserRole:      u.Role,
		UserStatus:    u.Status,
		RequestedRole: "admin",
		Status:        "pending",
		Organization:  organization,
		Message:       message,
		CreatedAt:     createdAt,
	}, nil
}

func (s *Store) LatestAccessRequestForUser(ctx context.Context, userID string) (AccessRequest, error) {
	return scanAccessRequest(s.Pool.QueryRow(ctx,
		accessRequestJoinSelect+` WHERE r.user_id=$1 ORDER BY r.created_at DESC, r.id DESC LIMIT 1`,
		userID,
	))
}

func (s *Store) WithdrawPendingAccessRequest(ctx context.Context, userID string) error {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var id string
	err = tx.QueryRow(ctx, `DELETE FROM access_requests WHERE user_id=$1 AND status='pending' RETURNING id::text`, userID).Scan(&id)
	if err != nil {
		return translate(err)
	}
	if _, err = tx.Exec(ctx, `INSERT INTO auth_audit(actor,target,action,at) VALUES ($1,$2,'access-request:withdrawn',now())`, userID, id); err != nil {
		return translate(err)
	}
	return translate(tx.Commit(ctx))
}

func (s *Store) PendingAccessRequestCount(ctx context.Context) (int, error) {
	var count int
	err := s.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM access_requests WHERE status='pending'`).Scan(&count)
	return count, translate(err)
}

func (s *Store) ListAccessRequests(ctx context.Context, statusFilter string, limit int) ([]AccessRequest, int, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	pendingCount, err := s.PendingAccessRequestCount(ctx)
	if err != nil {
		return nil, 0, err
	}
	var query string
	var args []any
	if statusFilter == "pending" || statusFilter == "approved" || statusFilter == "denied" {
		query = accessRequestJoinSelect + ` WHERE r.status=$1 ORDER BY r.created_at DESC, r.id DESC LIMIT $2`
		args = []any{statusFilter, limit}
	} else {
		query = accessRequestJoinSelect + ` ORDER BY CASE WHEN r.status='pending' THEN 0 ELSE 1 END, r.created_at DESC, r.id DESC LIMIT $1`
		args = []any{limit}
	}
	rows, err := s.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, translate(err)
	}
	defer rows.Close()
	out := []AccessRequest{}
	for rows.Next() {
		item, err := scanAccessRequest(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, item)
	}
	return out, pendingCount, rows.Err()
}

func (s *Store) DecideAccessRequest(ctx context.Context, actorID, requestID, decision, reviewNote string) (AccessRequest, error) {
	if decision != "approved" && decision != "denied" {
		return AccessRequest{}, errors.New("invalid decision")
	}
	if _, err := uuid.Parse(requestID); err != nil {
		return AccessRequest{}, ErrNotFound
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return AccessRequest{}, err
	}
	defer tx.Rollback(ctx)

	// Read target user_id first without locking so we always lock auth_users
	// before access_requests — matching CreateAccessRequest's lock order and
	// preventing deadlocks under concurrent submit + review.
	var targetUserID string
	err = tx.QueryRow(ctx, `SELECT user_id FROM access_requests WHERE id=$1`, requestID).Scan(&targetUserID)
	if err != nil {
		return AccessRequest{}, translate(err)
	}

	u, err := scanUser(tx.QueryRow(ctx, `SELECT `+userColumns+` FROM auth_users WHERE id=$1 FOR UPDATE`, targetUserID))
	if err != nil {
		return AccessRequest{}, err
	}

	var reqStatus string
	err = tx.QueryRow(ctx, `SELECT status FROM access_requests WHERE id=$1 FOR UPDATE`, requestID).Scan(&reqStatus)
	if err != nil {
		return AccessRequest{}, translate(err)
	}
	if reqStatus != "pending" {
		return AccessRequest{}, ErrConflict
	}

	if decision == "approved" && u.Status != "active" {
		return AccessRequest{}, ErrForbidden
	}

	if _, err = tx.Exec(ctx,
		`UPDATE access_requests SET status=$2,review_note=$3,reviewed_by=$4,reviewed_at=now() WHERE id=$1`,
		requestID, decision, reviewNote, actorID,
	); err != nil {
		return AccessRequest{}, translate(err)
	}

	if decision == "approved" && u.Role == "host" {
		if _, err = tx.Exec(ctx, `UPDATE auth_users SET role='admin' WHERE id=$1`, targetUserID); err != nil {
			return AccessRequest{}, translate(err)
		}
		if _, err = tx.Exec(ctx, `INSERT INTO auth_audit(actor,target,action,at) VALUES ($1,$2,'set-role:admin',now())`, actorID, targetUserID); err != nil {
			return AccessRequest{}, translate(err)
		}
	}
	if _, err = tx.Exec(ctx, `INSERT INTO auth_audit(actor,target,action,at) VALUES ($1,$2,$3,now())`, actorID, requestID, "access-request:"+decision); err != nil {
		return AccessRequest{}, translate(err)
	}

	updated, err := scanAccessRequest(tx.QueryRow(ctx, accessRequestJoinSelect+` WHERE r.id=$1`, requestID))
	if err != nil {
		return AccessRequest{}, err
	}
	if err = tx.Commit(ctx); err != nil {
		return AccessRequest{}, translate(err)
	}
	return updated, nil
}
