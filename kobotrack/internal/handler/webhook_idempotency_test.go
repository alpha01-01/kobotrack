package handler

import (
	"KoboTC/internal/repository"
	"KoboTC/internal/service"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestHubtelPaymentWebhook_DuplicateTransactionIgnored(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to open sqlmock: %v", err)
	}
	defer db.Close()

	paymentRepo := repository.NewPaymentRepository(db)
	h := &Handler{
		paymentService: service.NewPaymentService(paymentRepo),
	}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT COUNT(*) FROM payments WHERE transaction_ref = ?`)).
		WithArgs("TXN-123").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	body := `{"responseCode":"0000","data":{"transactionId":"TXN-123","amount":42.5,"customerMobileNumber":"0240000000","clientReference":"KOBOP-3-101-1700000000","status":"Success"}}`
	req := httptest.NewRequest(http.MethodPost, "/api/webhooks/hubtel-payment", strings.NewReader(body))
	rr := httptest.NewRecorder()

	h.HubtelPaymentWebhook(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}
	if !strings.Contains(rr.Body.String(), "duplicate callback ignored") {
		t.Fatalf("expected duplicate message, got %s", rr.Body.String())
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestHubtelPaymentWebhook_NewTransactionRecorded(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to open sqlmock: %v", err)
	}
	defer db.Close()

	paymentRepo := repository.NewPaymentRepository(db)
	h := &Handler{
		paymentService: service.NewPaymentService(paymentRepo),
	}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT COUNT(*) FROM payments WHERE transaction_ref = ?`)).
		WithArgs("TXN-456").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT COUNT(*) FROM payments WHERE school_id = ? AND transaction_ref = ?`)).
		WithArgs(17, "TXN-456").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	mock.ExpectQuery(regexp.QuoteMeta(`
		INSERT INTO payments (school_id, payment_id, transaction_ref, amount, sender_name, sender_phone, reference, provider, payment_date, status, import_batch)
		OUTPUT INSERTED.id, INSERTED.created_at
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)).
		WithArgs(
			17,
			sqlmock.AnyArg(),
			"TXN-456",
			88.9,
			"",
			"0241111111",
			"KOBOP-17-101-1700000000",
			"MTN",
			sqlmock.AnyArg(),
			"unmatched",
			"hubtel-webhook",
		).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow(81, time.Now()))

	body := `{"responseCode":"0000","data":{"transactionId":"TXN-456","amount":88.9,"customerMobileNumber":"0241111111","clientReference":"KOBOP-17-101-1700000000","status":"Success"}}`
	req := httptest.NewRequest(http.MethodPost, "/api/webhooks/hubtel-payment", strings.NewReader(body))
	rr := httptest.NewRecorder()

	h.HubtelPaymentWebhook(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}
	if !strings.Contains(rr.Body.String(), `"message":"ok"`) {
		t.Fatalf("expected ok message, got %s", rr.Body.String())
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

