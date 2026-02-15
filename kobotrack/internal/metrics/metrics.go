package metrics

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync/atomic"
)

var authMissingHeaderTotal atomic.Uint64
var authInvalidHeaderFormatTotal atomic.Uint64
var authTokenValidationFailedTotal atomic.Uint64
var authUnauthorizedTotal atomic.Uint64
var authForbiddenTotal atomic.Uint64

var webhookSignatureFailedTotal atomic.Uint64
var webhookPayloadInvalidTotal atomic.Uint64
var webhookDuplicateIgnoredTotal atomic.Uint64
var webhookProcessedTotal atomic.Uint64
var webhookProcessingFailedTotal atomic.Uint64

func IncAuthMissingHeader() {
	authMissingHeaderTotal.Add(1)
}

func IncAuthInvalidHeaderFormat() {
	authInvalidHeaderFormatTotal.Add(1)
}

func IncAuthTokenValidationFailed() {
	authTokenValidationFailedTotal.Add(1)
}

func IncAuthUnauthorized() {
	authUnauthorizedTotal.Add(1)
}

func IncAuthForbidden() {
	authForbiddenTotal.Add(1)
}

func IncWebhookSignatureFailed() {
	webhookSignatureFailedTotal.Add(1)
}

func IncWebhookPayloadInvalid() {
	webhookPayloadInvalidTotal.Add(1)
}

func IncWebhookDuplicateIgnored() {
	webhookDuplicateIgnoredTotal.Add(1)
}

func IncWebhookProcessed() {
	webhookProcessedTotal.Add(1)
}

func IncWebhookProcessingFailed() {
	webhookProcessingFailedTotal.Add(1)
}

func Snapshot() map[string]uint64 {
	return map[string]uint64{
		"kobotc_auth_missing_header_total":          authMissingHeaderTotal.Load(),
		"kobotc_auth_invalid_header_format_total":   authInvalidHeaderFormatTotal.Load(),
		"kobotc_auth_token_validation_failed_total": authTokenValidationFailedTotal.Load(),
		"kobotc_auth_unauthorized_total":            authUnauthorizedTotal.Load(),
		"kobotc_auth_forbidden_total":               authForbiddenTotal.Load(),
		"kobotc_webhook_signature_failed_total":     webhookSignatureFailedTotal.Load(),
		"kobotc_webhook_payload_invalid_total":      webhookPayloadInvalidTotal.Load(),
		"kobotc_webhook_duplicate_ignored_total":    webhookDuplicateIgnoredTotal.Load(),
		"kobotc_webhook_processed_total":            webhookProcessedTotal.Load(),
		"kobotc_webhook_processing_failed_total":    webhookProcessingFailedTotal.Load(),
	}
}

func RenderPrometheus() string {
	snapshot := Snapshot()
	keys := make([]string, 0, len(snapshot))
	for k := range snapshot {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var b strings.Builder
	for _, k := range keys {
		b.WriteString(fmt.Sprintf("%s %d\n", k, snapshot[k]))
	}
	return b.String()
}

func Handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(RenderPrometheus()))
}
