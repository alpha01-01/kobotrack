package service

import (
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestGeneratePaymentSummary_IncludesSchoolFilterWhenProvided(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to open sqlmock: %v", err)
	}
	defer db.Close()

	svc := &ReportService{db: db}
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 1, 31, 23, 59, 59, 0, time.UTC)

	q := `SELECT s.first_name + ' ' + s.last_name AS full_name, s.class_name, p.payment_date, a.amount, p.provider, o.description, p.transaction_ref, p.sender_name, p.sender_phone
	FROM allocations a
	JOIN payments p ON a.payment_id = p.id
	JOIN obligations o ON a.obligation_id = o.id
	JOIN accounts s ON o.account_id = s.id
	WHERE p.payment_date BETWEEN ? AND ? AND s.school_id = ? ORDER BY p.payment_date DESC, s.first_name, s.last_name`

	rows := sqlmock.NewRows([]string{"full_name", "class_name", "payment_date", "amount", "provider", "description", "transaction_ref", "sender_name", "sender_phone"}).
		AddRow("Jane Doe", "Grade 4", start, 250.0, "MTN", "Fees", "TX-1", "Parent", "0240000000")

	mock.ExpectQuery(regexp.QuoteMeta(q)).
		WithArgs(start, end, 99).
		WillReturnRows(rows)

	_, err = svc.GeneratePaymentSummary(PaymentSummaryFilters{
		StartDate: start,
		EndDate:   end,
		SchoolID:  99,
	})
	if err != nil {
		t.Fatalf("GeneratePaymentSummary returned error: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}
