package repository

import (
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestListBySchool_AppliesTenantFilter(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to open sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewUserRepository(db)
	now := time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC)

	query := `SELECT id, school_id, user_id, email, full_name, role, is_active, created_at, updated_at, last_login
	          FROM users WHERE school_id = ? ORDER BY created_at DESC`

	rows := sqlmock.NewRows([]string{
		"id", "school_id", "user_id", "email", "full_name", "role", "is_active", "created_at", "updated_at", "last_login",
	}).AddRow(
		7, 42, "USR-1", "viewer@tenant.com", "Viewer User", "viewer", true, now, now, now,
	)

	mock.ExpectQuery(regexp.QuoteMeta(query)).
		WithArgs(42).
		WillReturnRows(rows)

	users, err := repo.ListBySchool(42)
	if err != nil {
		t.Fatalf("ListBySchool returned error: %v", err)
	}
	if len(users) != 1 {
		t.Fatalf("expected 1 user, got %d", len(users))
	}
	if users[0].SchoolID != 42 {
		t.Fatalf("expected school_id 42, got %d", users[0].SchoolID)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestGetByEmailAndSchool_UsesSchoolScopedLookup(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to open sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewUserRepository(db)
	now := time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC)

	query := `SELECT id, school_id, user_id, email, password_hash, full_name, role, is_active,
	                 created_at, updated_at, last_login
	          FROM users WHERE school_id = ? AND email = ?`

	rows := sqlmock.NewRows([]string{
		"id", "school_id", "user_id", "email", "password_hash", "full_name", "role", "is_active", "created_at", "updated_at", "last_login",
	}).AddRow(
		8, 99, "USR-2", "admin@tenant.com", "hash", "Admin User", "admin", true, now, now, now,
	)

	mock.ExpectQuery(regexp.QuoteMeta(query)).
		WithArgs(99, "admin@tenant.com").
		WillReturnRows(rows)

	user, err := repo.GetByEmailAndSchool(99, "admin@tenant.com")
	if err != nil {
		t.Fatalf("GetByEmailAndSchool returned error: %v", err)
	}
	if user.SchoolID != 99 {
		t.Fatalf("expected school_id 99, got %d", user.SchoolID)
	}
	if user.Email != "admin@tenant.com" {
		t.Fatalf("expected email admin@tenant.com, got %s", user.Email)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

