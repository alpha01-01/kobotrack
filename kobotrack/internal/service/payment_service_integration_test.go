package service

import (
	"KoboTC/internal/domain"
	"KoboTC/internal/repository"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestCreatePayment_NewTransaction_InsertsPayment(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to open sqlmock: %v", err)
	}
	defer db.Close()

	repo := repository.NewPaymentRepository(db)
	svc := NewPaymentService(repo)

	p := &domain.Payment{
		SchoolID:       7,
		TransactionRef: "TXN-001",
		Amount:         120.5,
		SenderName:     "Parent A",
		SenderPhone:    "0240000000",
		Reference:      "Term fees",
		Provider:       "MTN",
		PaymentDate:    time.Now(),
		Status:         "unmatched",
		ImportBatch:    "webhook",
	}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT COUNT(*) FROM payments WHERE school_id = ? AND transaction_ref = ?`)).
		WithArgs(7, "TXN-001").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	mock.ExpectQuery(regexp.QuoteMeta(`
		INSERT INTO payments (school_id, payment_id, transaction_ref, amount, sender_name, sender_phone, reference, provider, payment_date, status, import_batch)
		OUTPUT INSERTED.id, INSERTED.created_at
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)).
		WithArgs(
			7,
			sqlmock.AnyArg(), // generated payment id
			"TXN-001",
			120.5,
			"Parent A",
			"0240000000",
			"Term fees",
			"MTN",
			sqlmock.AnyArg(),
			"unmatched",
			"webhook",
		).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow(55, time.Now()))

	if err := svc.CreatePayment(p); err != nil {
		t.Fatalf("CreatePayment returned error: %v", err)
	}
	if p.ID != 55 {
		t.Fatalf("expected inserted id 55, got %d", p.ID)
	}
	if p.PaymentID == "" {
		t.Fatalf("expected generated payment id")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestCreatePayment_DuplicateTransaction_SkipsInsert(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to open sqlmock: %v", err)
	}
	defer db.Close()

	repo := repository.NewPaymentRepository(db)
	svc := NewPaymentService(repo)

	p := &domain.Payment{
		SchoolID:       7,
		TransactionRef: "TXN-EXISTS",
		Amount:         100,
		Provider:       "MTN",
		PaymentDate:    time.Now(),
	}

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT COUNT(*) FROM payments WHERE school_id = ? AND transaction_ref = ?`)).
		WithArgs(7, "TXN-EXISTS").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	if err := svc.CreatePayment(p); err != nil {
		t.Fatalf("CreatePayment returned error: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}
