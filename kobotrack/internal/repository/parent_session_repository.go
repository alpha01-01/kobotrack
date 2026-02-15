package repository

import (
	"KoboTC/internal/domain"
	"database/sql"
	"fmt"
	"time"
)

type ParentSessionRepository struct {
	db *sql.DB
}

func NewParentSessionRepository(db *sql.DB) *ParentSessionRepository {
	return &ParentSessionRepository{db: db}
}

func (r *ParentSessionRepository) Create(session *domain.ParentSession) error {
	query := `
		INSERT INTO parent_sessions (session_id, account_id, parent_phone, token, expires_at)
		OUTPUT INSERTED.id, INSERTED.created_at
		VALUES (?, ?, ?, ?, ?)
	`
	return r.db.QueryRow(query,
		session.SessionID, session.StudentID, session.ParentPhone, session.Token, session.ExpiresAt,
	).Scan(&session.ID, &session.CreatedAt)
}

func (r *ParentSessionRepository) GetByToken(token string) (*domain.ParentSession, error) {
	session := &domain.ParentSession{}
	query := `SELECT id, session_id, account_id, parent_phone, token, expires_at, last_activity, created_at
	          FROM parent_sessions WHERE token = ? AND expires_at > GETDATE()`
	var lastActivity sql.NullTime
	err := r.db.QueryRow(query, token).Scan(
		&session.ID, &session.SessionID, &session.StudentID, &session.ParentPhone,
		&session.Token, &session.ExpiresAt, &lastActivity, &session.CreatedAt,
	)
	if lastActivity.Valid {
		session.LastActivity = lastActivity.Time
	}
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("session not found or expired")
	}
	return session, err
}

func (r *ParentSessionRepository) DeleteByToken(token string) error {
	query := `DELETE FROM parent_sessions WHERE token = ?`
	_, err := r.db.Exec(query, token)
	return err
}

func (r *ParentSessionRepository) UpdateLastActivityByToken(token string, t time.Time) error {
	query := `UPDATE parent_sessions SET last_activity = ? WHERE token = ?`
	_, err := r.db.Exec(query, t, token)
	return err
}
