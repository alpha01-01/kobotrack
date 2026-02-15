package repository

import (
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestBeginAttempt_NewEvent_NoSkip(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to open sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewWebhookEventRepository(db)

	mock.ExpectExec(regexp.QuoteMeta(`INSERT INTO webhook_events
		(provider, event_key, status, attempts, first_seen_at, last_seen_at, last_request_id, last_ip_address, last_payload)
		VALUES (?, ?, 'processing', 1, GETDATE(), GETDATE(), ?, ?, ?)`)).
		WithArgs("hubtel", "txn-1", "req-1", "127.0.0.1", "{}").
		WillReturnResult(sqlmock.NewResult(1, 1))

	skip, err := repo.BeginAttempt("hubtel", "txn-1", "req-1", "127.0.0.1", "{}")
	if err != nil {
		t.Fatalf("BeginAttempt returned error: %v", err)
	}
	if skip {
		t.Fatalf("expected skip=false for new event")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestBeginAttempt_ProcessedDuplicate_SkipTrue(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to open sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewWebhookEventRepository(db)

	mock.ExpectExec(regexp.QuoteMeta(`INSERT INTO webhook_events
		(provider, event_key, status, attempts, first_seen_at, last_seen_at, last_request_id, last_ip_address, last_payload)
		VALUES (?, ?, 'processing', 1, GETDATE(), GETDATE(), ?, ?, ?)`)).
		WithArgs("hubtel", "txn-2", "req-2", "127.0.0.1", "{}").
		WillReturnError(errors.New("Violation of UNIQUE KEY constraint 'uq_webhook_events_provider_event_key'"))

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT status FROM webhook_events WHERE provider = ? AND event_key = ?`)).
		WithArgs("hubtel", "txn-2").
		WillReturnRows(sqlmock.NewRows([]string{"status"}).AddRow("processed"))

	mock.ExpectExec(regexp.QuoteMeta(`UPDATE webhook_events
			SET attempts = attempts + 1, last_seen_at = GETDATE(), last_request_id = ?, last_ip_address = ?, last_payload = ?
			WHERE provider = ? AND event_key = ?`)).
		WithArgs("req-2", "127.0.0.1", "{}", "hubtel", "txn-2").
		WillReturnResult(sqlmock.NewResult(0, 1))

	skip, err := repo.BeginAttempt("hubtel", "txn-2", "req-2", "127.0.0.1", "{}")
	if err != nil {
		t.Fatalf("BeginAttempt returned error: %v", err)
	}
	if !skip {
		t.Fatalf("expected skip=true for already processed event")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestBeginAttempt_ProcessingDuplicate_SkipTrue(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to open sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewWebhookEventRepository(db)

	mock.ExpectExec(regexp.QuoteMeta(`INSERT INTO webhook_events
		(provider, event_key, status, attempts, first_seen_at, last_seen_at, last_request_id, last_ip_address, last_payload)
		VALUES (?, ?, 'processing', 1, GETDATE(), GETDATE(), ?, ?, ?)`)).
		WithArgs("hubtel", "txn-3", "req-3", "127.0.0.1", "{}").
		WillReturnError(errors.New("Violation of UNIQUE KEY constraint 'uq_webhook_events_provider_event_key'"))

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT status FROM webhook_events WHERE provider = ? AND event_key = ?`)).
		WithArgs("hubtel", "txn-3").
		WillReturnRows(sqlmock.NewRows([]string{"status"}).AddRow("processing"))

	mock.ExpectExec(regexp.QuoteMeta(`UPDATE webhook_events
			SET attempts = attempts + 1, last_seen_at = GETDATE(), last_request_id = ?, last_ip_address = ?, last_payload = ?
			WHERE provider = ? AND event_key = ?`)).
		WithArgs("req-3", "127.0.0.1", "{}", "hubtel", "txn-3").
		WillReturnResult(sqlmock.NewResult(0, 1))

	skip, err := repo.BeginAttempt("hubtel", "txn-3", "req-3", "127.0.0.1", "{}")
	if err != nil {
		t.Fatalf("BeginAttempt returned error: %v", err)
	}
	if !skip {
		t.Fatalf("expected skip=true for in-flight processing event")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestBeginAttempt_FailedEvent_ReentersProcessing(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to open sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewWebhookEventRepository(db)

	mock.ExpectExec(regexp.QuoteMeta(`INSERT INTO webhook_events
		(provider, event_key, status, attempts, first_seen_at, last_seen_at, last_request_id, last_ip_address, last_payload)
		VALUES (?, ?, 'processing', 1, GETDATE(), GETDATE(), ?, ?, ?)`)).
		WithArgs("hubtel", "txn-4", "req-4", "127.0.0.1", "{}").
		WillReturnError(errors.New("Violation of UNIQUE KEY constraint 'uq_webhook_events_provider_event_key'"))

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT status FROM webhook_events WHERE provider = ? AND event_key = ?`)).
		WithArgs("hubtel", "txn-4").
		WillReturnRows(sqlmock.NewRows([]string{"status"}).AddRow("failed"))

	mock.ExpectExec(regexp.QuoteMeta(`UPDATE webhook_events
		SET status = 'processing', attempts = attempts + 1, last_seen_at = GETDATE(), last_request_id = ?, last_ip_address = ?, last_payload = ?, error_message = NULL
		WHERE provider = ? AND event_key = ?`)).
		WithArgs("req-4", "127.0.0.1", "{}", "hubtel", "txn-4").
		WillReturnResult(sqlmock.NewResult(0, 1))

	skip, err := repo.BeginAttempt("hubtel", "txn-4", "req-4", "127.0.0.1", "{}")
	if err != nil {
		t.Fatalf("BeginAttempt returned error: %v", err)
	}
	if skip {
		t.Fatalf("expected skip=false for failed event retry")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}
