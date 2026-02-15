package handler

import (
	"KoboTC/internal/domain"
	"KoboTC/internal/middleware"
	"context"
	"net/http/httptest"
	"testing"
)

func TestResolveReportSchoolID_NonPlatformAdminAlwaysOwnSchool(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/reports/payments?school_id=999", nil)
	user := &domain.User{Role: "admin", SchoolID: 12}
	ctx := context.WithValue(req.Context(), middleware.UserContextKey, user)
	req = req.WithContext(ctx)

	got := resolveReportSchoolID(req)
	if got != 12 {
		t.Fatalf("expected school_id 12, got %d", got)
	}
}

func TestResolveReportSchoolID_PlatformAdminCanOverrideSchool(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/reports/payments?school_id=44", nil)
	user := &domain.User{Role: "system_admin", SchoolID: 12}
	ctx := context.WithValue(req.Context(), middleware.UserContextKey, user)
	req = req.WithContext(ctx)

	got := resolveReportSchoolID(req)
	if got != 44 {
		t.Fatalf("expected school_id 44, got %d", got)
	}
}

func TestResolveReportSchoolID_PlatformAdminFallsBackToOwnSchool(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/reports/payments", nil)
	user := &domain.User{Role: "system_admin", SchoolID: 12}
	ctx := context.WithValue(req.Context(), middleware.UserContextKey, user)
	req = req.WithContext(ctx)

	got := resolveReportSchoolID(req)
	if got != 12 {
		t.Fatalf("expected school_id 12, got %d", got)
	}
}

func TestResolveReportSchoolID_NonPlatformCannotOverrideSchool(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/reports/payments?school_id=44", nil)
	user := &domain.User{Role: "viewer", SchoolID: 12}
	ctx := context.WithValue(req.Context(), middleware.UserContextKey, user)
	req = req.WithContext(ctx)

	got := resolveReportSchoolID(req)
	if got != 12 {
		t.Fatalf("expected school_id 12, got %d", got)
	}
}
