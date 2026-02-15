package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestExtractWebhookSecret(t *testing.T) {
	t.Run("x-hubtel-signature preferred", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/webhooks/hubtel-payment", nil)
		req.Header.Set("X-Hubtel-Signature", "sig-1")
		req.Header.Set("X-Webhook-Secret", "sig-2")
		req.Header.Set("Authorization", "Bearer sig-3")
		if got := extractWebhookSecret(req); got != "sig-1" {
			t.Fatalf("expected sig-1, got %q", got)
		}
	})

	t.Run("fallback to x-webhook-secret", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/webhooks/hubtel-payment", nil)
		req.Header.Set("X-Webhook-Secret", "sig-2")
		if got := extractWebhookSecret(req); got != "sig-2" {
			t.Fatalf("expected sig-2, got %q", got)
		}
	})

	t.Run("fallback to bearer token", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/webhooks/hubtel-payment", nil)
		req.Header.Set("Authorization", "Bearer sig-3")
		if got := extractWebhookSecret(req); got != "sig-3" {
			t.Fatalf("expected sig-3, got %q", got)
		}
	})
}

func TestIsValidWebhookSecret(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/webhooks/hubtel-payment", nil)
	req.Header.Set("X-Hubtel-Signature", "expected-secret")

	if !isValidWebhookSecret(req, "expected-secret") {
		t.Fatalf("expected secret to be valid")
	}
	if isValidWebhookSecret(req, "wrong-secret") {
		t.Fatalf("expected wrong secret to be invalid")
	}
	if !isValidWebhookSecret(req, "") {
		t.Fatalf("empty expected secret should bypass validation")
	}
}
