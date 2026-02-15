package repository

import (
	"KoboTC/internal/domain"
	"database/sql"
	"fmt"
	"time"
)

type SessionRepository struct {
	db *sql.DB
}

func NewSessionRepository(db *sql.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

func (r *SessionRepository) Create(session *domain.Session) error {
	query := `
		INSERT INTO sessions (session_id, user_id, token, expires_at)
		OUTPUT INSERTED.id, INSERTED.created_at
		VALUES (?, ?, ?, ?)
	`
	return r.db.QueryRow(query,
		session.SessionID, session.UserID, session.Token, session.ExpiresAt,
	).Scan(&session.ID, &session.CreatedAt)
}

func (r *SessionRepository) GetByToken(token string) (*domain.Session, error) {
	session := &domain.Session{}
	query := `SELECT id, session_id, user_id, token, expires_at, created_at
	          FROM sessions WHERE token = ? AND expires_at > GETDATE()`
	err := r.db.QueryRow(query, token).Scan(
		&session.ID, &session.SessionID, &session.UserID,
		&session.Token, &session.ExpiresAt, &session.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("session not found or expired")
	}
	return session, err
}

func (r *SessionRepository) DeleteByToken(token string) error {
	query := `DELETE FROM sessions WHERE token = ?`
	_, err := r.db.Exec(query, token)
	return err
}

func (r *SessionRepository) DeleteByUserID(userID int) error {
	query := `DELETE FROM sessions WHERE user_id = ?`
	_, err := r.db.Exec(query, userID)
	return err
}

func (r *SessionRepository) CleanExpired() error {
	query := `DELETE FROM sessions WHERE expires_at < GETDATE()`
	_, err := r.db.Exec(query)
	return err
}

// UpdateLastActivityByToken sets last_activity for a session identified by token
func (r *SessionRepository) UpdateLastActivityByToken(token string, t time.Time) error {
	query := `UPDATE sessions SET last_activity = ? WHERE token = ?`
	_, err := r.db.Exec(query, t, token)
	return err
}

// DeleteExpiredInactive removes sessions that are expired OR whose last_activity is older than cutoff
func (r *SessionRepository) DeleteExpiredInactive(cutoff time.Time) error {
	query := `DELETE FROM sessions WHERE expires_at < GETDATE() OR (last_activity IS NOT NULL AND last_activity < ?)`
	_, err := r.db.Exec(query, cutoff)
	return err
}
