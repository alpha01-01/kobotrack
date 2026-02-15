package service

import (
	"KoboTC/internal/repository"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestGetDashboard_AllSchoolsScope(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to open sqlmock: %v", err)
	}
	defer db.Close()

	svc := NewDashboardService(
		repository.NewChargeRepository(db),
		repository.NewPaymentRepository(db),
		repository.NewLedgerRepository(db),
		repository.NewStudentRepository(db),
	)

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT ISNULL(SUM(amount), 0) FROM obligations`)).
		WillReturnRows(sqlmock.NewRows([]string{"total"}).AddRow(1000.0))
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT ISNULL(SUM(a.amount), 0) FROM allocations a`)).
		WillReturnRows(sqlmock.NewRows([]string{"total"}).AddRow(600.0))
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT COUNT(*) FROM payments WHERE status = 'unmatched'`)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(5))
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT COUNT(*) FROM obligations`)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(25))
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT COUNT(*) FROM payments`)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(12))
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT COUNT(*) FROM accounts WHERE account_type = 'student'`)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(40))

	d, err := svc.GetDashboard(0)
	if err != nil {
		t.Fatalf("GetDashboard returned error: %v", err)
	}
	if d.TotalExpected != 1000.0 || d.TotalCollected != 600.0 {
		t.Fatalf("unexpected totals: expected 1000/600 got %.2f/%.2f", d.TotalExpected, d.TotalCollected)
	}
	if d.UnmatchedPayments != 5 || d.TotalCharges != 25 || d.TotalPayments != 12 || d.TotalStudents != 40 {
		t.Fatalf("unexpected counts: %+v", d)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}
