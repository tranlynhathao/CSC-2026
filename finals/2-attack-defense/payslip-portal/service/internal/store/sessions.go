package store

import (
	"context"
	"crypto/rand"
	"fmt"
	"time"
)

func (s *Store) CreateSession(ctx context.Context, sessionID, userID string, expiry time.Time) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO sessions (sid, user_id, expires_at) VALUES ($1, $2, $3)`, sessionID, userID, expiry)
	if err != nil {
		return fmt.Errorf("create session: %w", err)
	}
	return nil
}

func (s *Store) GetSessionUser(ctx context.Context, sessionID, userID string) (User, error) {
	var user User
	err := s.db.QueryRowContext(ctx, `
		SELECT u.id, u.name, u.email, u.role
		FROM sessions AS sess
		JOIN users AS u ON u.id = sess.user_id
		WHERE sess.sid = $1 AND sess.user_id = $2 AND sess.expires_at > now()`, sessionID, userID).Scan(
		&user.ID, &user.Name, &user.Email, &user.Role,
	)
	if err != nil {
		return User{}, fmt.Errorf("get session user: %w", err)
	}
	return user, nil
}

func (s *Store) DeleteSession(ctx context.Context, sessionID string) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE sid = $1`, sessionID); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

func (s *Store) PruneSessions(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at <= now()`); err != nil {
		return fmt.Errorf("prune expired sessions: %w", err)
	}
	return nil
}

func (s *Store) SessionKey(ctx context.Context) ([32]byte, error) {
	var key [32]byte
	if _, err := rand.Read(key[:]); err != nil {
		return [32]byte{}, fmt.Errorf("generate session key: %w", err)
	}
	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO app_secrets (name, value) VALUES ('session_key', $1)
		ON CONFLICT (name) DO NOTHING`, key[:]); err != nil {
		return [32]byte{}, fmt.Errorf("store session key: %w", err)
	}
	var stored []byte
	if err := s.db.QueryRowContext(ctx, `SELECT value FROM app_secrets WHERE name = 'session_key'`).Scan(&stored); err != nil {
		return [32]byte{}, fmt.Errorf("read session key: %w", err)
	}
	if len(stored) != len(key) {
		return [32]byte{}, fmt.Errorf("stored session key has invalid length %d", len(stored))
	}
	copy(key[:], stored)
	return key, nil
}
