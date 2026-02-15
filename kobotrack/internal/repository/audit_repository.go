package repository

import (
	"KoboTC/internal/domain"
	"database/sql"
	"encoding/json"
)

type AuditRepository struct {
	db *sql.DB
}

func NewAuditRepository(db *sql.DB) *AuditRepository {
	return &AuditRepository{db: db}
}

func (r *AuditRepository) Create(log *domain.AuditLog) error {
	query := `
		INSERT INTO audit_log (user_id, action, entity_type, entity_id, details, ip_address)
		OUTPUT INSERTED.id, INSERTED.created_at
		VALUES (?, ?, ?, ?, ?, ?)
	`
	return r.db.QueryRow(query,
		log.UserID, log.Action, log.EntityType, log.EntityID, log.Details, log.IPAddress,
	).Scan(&log.ID, &log.CreatedAt)
}

func (r *AuditRepository) GetByUserID(userID int, limit int) ([]domain.AuditLog, error) {
	query := `SELECT TOP (?) id, user_id, action, entity_type, entity_id, details, ip_address, created_at
	          FROM audit_log WHERE user_id = ? ORDER BY created_at DESC`
	rows, err := r.db.Query(query, limit, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []domain.AuditLog
	for rows.Next() {
		var log domain.AuditLog
		var (
			userID     sql.NullInt64
			entityType sql.NullString
			entityID   sql.NullString
			details    sql.NullString
			ipAddress  sql.NullString
		)

		if err := rows.Scan(&log.ID, &userID, &log.Action, &entityType, &entityID,
			&details, &ipAddress, &log.CreatedAt); err != nil {
			return nil, err
		}

		if userID.Valid {
			uid := int(userID.Int64)
			log.UserID = &uid
		}
		if entityType.Valid {
			log.EntityType = entityType.String
		}
		if entityID.Valid {
			log.EntityID = entityID.String
		}
		if details.Valid {
			log.Details = details.String
		}
		if ipAddress.Valid {
			log.IPAddress = ipAddress.String
		}

		logs = append(logs, log)
	}
	return logs, nil
}

// Log creates an audit log entry for rate-limit and auth events (actor can be email for unauthenticated actions)
func (r *AuditRepository) Log(action, actor, ip string, details map[string]interface{}) {
	detailsJSON := ""
	if len(details) > 0 {
		b, _ := json.Marshal(details)
		detailsJSON = string(b)
	}
	log := &domain.AuditLog{
		UserID:     nil,
		Action:     action,
		EntityType: "auth",
		EntityID:   actor,
		Details:    detailsJSON,
		IPAddress:  ip,
	}
	r.Create(log)
}

func (r *AuditRepository) GetRecent(limit int) ([]domain.AuditLog, error) {
	query := `SELECT TOP (?) id, user_id, action, entity_type, entity_id, details, ip_address, created_at
	          FROM audit_log ORDER BY created_at DESC`
	rows, err := r.db.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []domain.AuditLog
	for rows.Next() {
		var log domain.AuditLog
		var userID sql.NullInt64
		var entityType, entityID, details, ipAddress sql.NullString

		if err := rows.Scan(&log.ID, &userID, &log.Action, &entityType, &entityID,
			&details, &ipAddress, &log.CreatedAt); err != nil {
			return nil, err
		}

		if userID.Valid {
			uid := int(userID.Int64)
			log.UserID = &uid
		}
		if entityType.Valid {
			log.EntityType = entityType.String
		}
		if entityID.Valid {
			log.EntityID = entityID.String
		}
		if details.Valid {
			log.Details = details.String
		}
		if ipAddress.Valid {
			log.IPAddress = ipAddress.String
		}

		logs = append(logs, log)
	}
	return logs, nil
}
