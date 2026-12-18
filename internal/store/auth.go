package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// AuthUser is someone who can log in to apps with a login in front of them
// (http-auth). Passwords are stored as bcrypt hashes.
type AuthUser struct {
	Name         string
	PasswordHash string
	TOTPSecret   string // base32; empty without a second factor
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (s *Store) AuthUsers(ctx context.Context) ([]AuthUser, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT name, password_hash, totp_secret, created_at, updated_at FROM auth_users ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AuthUser
	for rows.Next() {
		var u AuthUser
		var created, updated int64
		if err := rows.Scan(&u.Name, &u.PasswordHash, &u.TOTPSecret, &created, &updated); err != nil {
			return nil, err
		}
		u.CreatedAt, u.UpdatedAt = fromUnix(created), fromUnix(updated)
		out = append(out, u)
	}
	return out, rows.Err()
}

func (s *Store) AuthUser(ctx context.Context, name string) (*AuthUser, error) {
	var u AuthUser
	var created, updated int64
	err := s.db.QueryRowContext(ctx, "SELECT name, password_hash, totp_secret, created_at, updated_at FROM auth_users WHERE name = ?", name).
		Scan(&u.Name, &u.PasswordHash, &u.TOTPSecret, &created, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, &NotFoundError{What: "User " + name}
	}
	u.CreatedAt, u.UpdatedAt = fromUnix(created), fromUnix(updated)
	return &u, err
}

// CreateAuthUser adds a user; it fails if the name is taken.
func (s *Store) CreateAuthUser(ctx context.Context, name, passwordHash string) error {
	now := unix(s.now())
	_, err := s.db.ExecContext(ctx, "INSERT INTO auth_users (name, password_hash, created_at, updated_at) VALUES (?, ?, ?, ?)",
		name, passwordHash, now, now)
	if isUniqueViolation(err) {
		return &ExistsError{What: "User " + name}
	}
	return err
}

// SetAuthUserPassword changes a user's password, which ends their sessions.
func (s *Store) SetAuthUserPassword(ctx context.Context, name, passwordHash string) error {
	return s.updateAuthUser(ctx, name, "password_hash", passwordHash)
}

// SetAuthUserTOTP sets (or, with "", removes) a user's second factor.
func (s *Store) SetAuthUserTOTP(ctx context.Context, name, secret string) error {
	return s.updateAuthUser(ctx, name, "totp_secret", secret)
}

func (s *Store) updateAuthUser(ctx context.Context, name, column, value string) error {
	res, err := s.db.ExecContext(ctx, "UPDATE auth_users SET "+column+" = ?, updated_at = ? WHERE name = ?", value, unix(s.now()), name)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return &NotFoundError{What: "User " + name}
	}
	return nil
}

func (s *Store) DeleteAuthUser(ctx context.Context, name string) error {
	res, err := s.db.ExecContext(ctx, "DELETE FROM auth_users WHERE name = ?", name)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return &NotFoundError{What: "User " + name}
	}
	_, err = s.db.ExecContext(ctx, "DELETE FROM auth_tokens WHERE user_name = ?", name)
	return err
}

// AuthShare is a link into one app for anyone holding it, until it expires.
// Only the token's hash is kept.
type AuthShare struct {
	ID        string
	App       string
	TokenHash string
	Note      string
	ExpiresAt time.Time
	CreatedAt time.Time
}

// CreateAuthShare adds a link, and forgets those that expired.
func (s *Store) CreateAuthShare(ctx context.Context, sh *AuthShare) error {
	id, err := appID(ctx, s.db, sh.App)
	if err != nil {
		return err
	}
	if _, err := s.db.ExecContext(ctx, "DELETE FROM auth_shares WHERE expires_at <= ?", unix(s.now())); err != nil {
		return err
	}
	sh.CreatedAt = s.now().UTC().Truncate(time.Second)
	_, err = s.db.ExecContext(ctx, "INSERT INTO auth_shares (id, app_id, token_hash, note, expires_at, created_at) VALUES (?, ?, ?, ?, ?, ?)",
		sh.ID, id, sh.TokenHash, sh.Note, unix(sh.ExpiresAt), unix(sh.CreatedAt))
	if isUniqueViolation(err) {
		return &ExistsError{What: "Share " + sh.ID}
	}
	return err
}

// AuthShares lists the links into app ("" for every app's) that haven't
// expired.
func (s *Store) AuthShares(ctx context.Context, app string) ([]AuthShare, error) {
	q := "SELECT s.id, a.name, s.token_hash, s.note, s.expires_at, s.created_at FROM auth_shares s JOIN apps a ON a.id = s.app_id WHERE s.expires_at > ?"
	args := []any{unix(s.now())}
	if app != "" {
		q += " AND a.name = ?"
		args = append(args, app)
	}
	rows, err := s.db.QueryContext(ctx, q+" ORDER BY s.created_at, s.id", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AuthShare
	for rows.Next() {
		var sh AuthShare
		var expires, created int64
		if err := rows.Scan(&sh.ID, &sh.App, &sh.TokenHash, &sh.Note, &expires, &created); err != nil {
			return nil, err
		}
		sh.ExpiresAt, sh.CreatedAt = fromUnix(expires), fromUnix(created)
		out = append(out, sh)
	}
	return out, rows.Err()
}

// DeleteAuthShare revokes one of app's links.
func (s *Store) DeleteAuthShare(ctx context.Context, app, id string) error {
	appID, err := appID(ctx, s.db, app)
	if err != nil {
		return err
	}
	res, err := s.db.ExecContext(ctx, "DELETE FROM auth_shares WHERE app_id = ? AND id = ?", appID, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return &NotFoundError{What: "Share " + id + " of " + app}
	}
	return nil
}

// AuthToken lets a client holding it into one app as a user, sent as
// "Authorization: Bearer <token>". Only the token's hash is kept.
type AuthToken struct {
	ID        string
	App       string
	User      string
	TokenHash string
	Note      string
	ExpiresAt time.Time // zero: until revoked
	CreatedAt time.Time
}

// CreateAuthToken adds a token, and forgets those that expired.
func (s *Store) CreateAuthToken(ctx context.Context, tk *AuthToken) error {
	id, err := appID(ctx, s.db, tk.App)
	if err != nil {
		return err
	}
	if _, err := s.db.ExecContext(ctx, "DELETE FROM auth_tokens WHERE expires_at > 0 AND expires_at <= ?", unix(s.now())); err != nil {
		return err
	}
	var expires int64
	if !tk.ExpiresAt.IsZero() {
		expires = unix(tk.ExpiresAt)
	}
	tk.CreatedAt = s.now().UTC().Truncate(time.Second)
	_, err = s.db.ExecContext(ctx, "INSERT INTO auth_tokens (id, app_id, user_name, token_hash, note, expires_at, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
		tk.ID, id, tk.User, tk.TokenHash, tk.Note, expires, unix(tk.CreatedAt))
	if isUniqueViolation(err) {
		return &ExistsError{What: "Token " + tk.ID}
	}
	return err
}

// AuthTokens lists the tokens into app ("" for every app's) that haven't
// expired.
func (s *Store) AuthTokens(ctx context.Context, app string) ([]AuthToken, error) {
	q := "SELECT t.id, a.name, t.user_name, t.token_hash, t.note, t.expires_at, t.created_at FROM auth_tokens t JOIN apps a ON a.id = t.app_id WHERE (t.expires_at = 0 OR t.expires_at > ?)"
	args := []any{unix(s.now())}
	if app != "" {
		q += " AND a.name = ?"
		args = append(args, app)
	}
	rows, err := s.db.QueryContext(ctx, q+" ORDER BY t.created_at, t.id", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AuthToken
	for rows.Next() {
		var tk AuthToken
		var expires, created int64
		if err := rows.Scan(&tk.ID, &tk.App, &tk.User, &tk.TokenHash, &tk.Note, &expires, &created); err != nil {
			return nil, err
		}
		if expires != 0 {
			tk.ExpiresAt = fromUnix(expires)
		}
		tk.CreatedAt = fromUnix(created)
		out = append(out, tk)
	}
	return out, rows.Err()
}

// DeleteAuthToken revokes one of app's tokens.
func (s *Store) DeleteAuthToken(ctx context.Context, app, id string) error {
	appID, err := appID(ctx, s.db, app)
	if err != nil {
		return err
	}
	res, err := s.db.ExecContext(ctx, "DELETE FROM auth_tokens WHERE app_id = ? AND id = ?", appID, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return &NotFoundError{What: "Token " + id + " of " + app}
	}
	return nil
}
