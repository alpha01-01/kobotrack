package service

import (
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestGetCollectionRate(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to open sqlmock: %v", err)
	}
	defer db.Close()

	svc := &ReportService{db: db}

	term := "2026-T1"

	// Expect total charges (scoped by school via accounts when schoolID > 0; here schoolID=0)
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COALESCE(SUM(o.amount),0) FROM obligations o JOIN accounts s ON o.account_id = s.id WHERE o.term = ?")).
		WithArgs(term).
		WillReturnRows(sqlmock.NewRows([]string{"sum"}).AddRow(1000.0))

	// Expect total collected
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COALESCE(SUM(a.amount),0) FROM allocations a JOIN obligations o ON a.obligation_id = o.id JOIN accounts s ON o.account_id = s.id WHERE o.term = ?")).
		WithArgs(term).
		WillReturnRows(sqlmock.NewRows([]string{"sum"}).AddRow(700.0))

	// Expect total students
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(DISTINCT s.id) FROM accounts s LEFT JOIN obligations o ON s.id = o.account_id AND o.term = ?")).
		WithArgs(term).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(10))

	// Expect breakdown counts
	// The large query is matched with a regex
	mock.ExpectQuery(regexp.MustCompile(`SELECT\s+SUM\(CASE WHEN bal = 0 THEN 1 ELSE 0 END\)`).String()).
		WithArgs(term).
		WillReturnRows(sqlmock.NewRows([]string{"paid_in_full", "partial_paid", "no_payment", "avg_bal"}).AddRow(4, 3, 3, 50.0))

	metrics, err := svc.GetCollectionRate(term, 0)
	if err != nil {
		t.Fatalf("GetCollectionRate returned error: %v", err)
	}

	if metrics.TotalChargesAmount != 1000.0 {
		t.Errorf("expected total charges 1000, got %v", metrics.TotalChargesAmount)
	}
	if metrics.TotalCollected != 700.0 {
		t.Errorf("expected total collected 700, got %v", metrics.TotalCollected)
	}
	if metrics.TotalStudents != 10 {
		t.Errorf("expected total students 10, got %v", metrics.TotalStudents)
	}
	if metrics.StudentsPaidInFull != 4 {
		t.Errorf("expected paid in full 4, got %v", metrics.StudentsPaidInFull)
	}
	if metrics.StudentsPartialPaid != 3 {
		t.Errorf("expected partial 3, got %v", metrics.StudentsPartialPaid)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestGeneratePaymentSummary(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to open sqlmock: %v", err)
	}
	defer db.Close()

	svc := &ReportService{db: db}

	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 1, 31, 23, 59, 59, 0, time.UTC)

	rows := sqlmock.NewRows([]string{"full_name", "class_name", "payment_date", "amount", "provider", "description", "transaction_ref", "sender_name", "sender_phone"}).
		AddRow("John Doe", "Primary 5", start, 500.0, "MTN", "Tuition", "TX123", "Parent A", "0244123456")

	mock.ExpectQuery(regexp.QuoteMeta("SELECT s.first_name + ' ' + s.last_name AS full_name, s.class_name, p.payment_date, a.amount, p.provider, o.description, p.transaction_ref, p.sender_name, p.sender_phone\n\tFROM allocations a\n\tJOIN payments p ON a.payment_id = p.id\n\tJOIN obligations o ON a.obligation_id = o.id\n\tJOIN accounts s ON o.account_id = s.id\n\tWHERE p.payment_date BETWEEN ? AND ?")).
		WithArgs(start, end).
		WillReturnRows(rows)

	filters := PaymentSummaryFilters{StartDate: start, EndDate: end}
	out, err := svc.GeneratePaymentSummary(filters)
	if err != nil {
		t.Fatalf("GeneratePaymentSummary error: %v", err)
	}
	if len(out) != 1 {
		t.Fatalf("expected 1 row, got %d", len(out))
	}
	if out[0].StudentName != "John Doe" {
		t.Errorf("unexpected student name: %s", out[0].StudentName)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}
