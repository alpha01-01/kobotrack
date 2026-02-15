package repository

import (
	"database/sql"
	"strings"
)

type WebhookEventRepository struct {
	db *sql.DB
}

func NewWebhookEventRepository(db *sql.DB) *WebhookEventRepository {
	return &WebhookEventRepository{db: db}
}

// BeginAttempt marks a webhook event as processing.
// Returns skip=true when event is already processed and should be ignored.
func (r *WebhookEventRepository) BeginAttempt(provider, eventKey, requestID, ip, payload string) (bool, error) {
	insertQuery := `INSERT INTO webhook_events
		(provider, event_key, status, attempts, first_seen_at, last_seen_at, last_request_id, last_ip_address, last_payload)
		VALUES (?, ?, 'processing', 1, GETDATE(), GETDATE(), ?, ?, ?)`
	_, err := r.db.Exec(insertQuery, provider, eventKey, requestID, ip, payload)
	if err == nil {
		return false, nil
	}
	if !isUniqueViolation(err) {
		return false, err
	}

	var status string
	err = r.db.QueryRow(`SELECT status FROM webhook_events WHERE provider = ? AND event_key = ?`, provider, eventKey).Scan(&status)
	if err != nil {
		return false, err
	}

	if strings.EqualFold(status, "processed") {
		_, _ = r.db.Exec(`UPDATE webhook_events
			SET attempts = attempts + 1, last_seen_at = GETDATE(), last_request_id = ?, last_ip_address = ?, last_payload = ?
			WHERE provider = ? AND event_key = ?`,
			requestID, ip, payload, provider, eventKey)
		return true, nil
	}
	if strings.EqualFold(status, "processing") {
		_, _ = r.db.Exec(`UPDATE webhook_events
			SET attempts = attempts + 1, last_seen_at = GETDATE(), last_request_id = ?, last_ip_address = ?, last_payload = ?
			WHERE provider = ? AND event_key = ?`,
			requestID, ip, payload, provider, eventKey)
		return true, nil
	}

	_, err = r.db.Exec(`UPDATE webhook_events
		SET status = 'processing', attempts = attempts + 1, last_seen_at = GETDATE(), last_request_id = ?, last_ip_address = ?, last_payload = ?, error_message = NULL
		WHERE provider = ? AND event_key = ?`,
		requestID, ip, payload, provider, eventKey)
	if err != nil {
		return false, err
	}
	return false, nil
}

func (r *WebhookEventRepository) MarkProcessed(provider, eventKey string) error {
	_, err := r.db.Exec(`UPDATE webhook_events
		SET status = 'processed', processed_at = GETDATE(), last_seen_at = GETDATE(), error_message = NULL
		WHERE provider = ? AND event_key = ?`, provider, eventKey)
	return err
}

func (r *WebhookEventRepository) MarkFailed(provider, eventKey, errMsg string) error {
	_, err := r.db.Exec(`UPDATE webhook_events
		SET status = 'failed', last_seen_at = GETDATE(), error_message = ?
		WHERE provider = ? AND event_key = ?`, errMsg, provider, eventKey)
	return err
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate key") ||
		strings.Contains(msg, "unique key") ||
		strings.Contains(msg, "violation of unique")
}
