package metrics

import (
	"strings"
	"testing"
)

func TestRenderPrometheusContainsKnownCounters(t *testing.T) {
	IncAuthMissingHeader()
	IncWebhookProcessed()

	out := RenderPrometheus()
	if !strings.Contains(out, "kobotc_auth_missing_header_total") {
		t.Fatalf("expected auth metric in output")
	}
	if !strings.Contains(out, "kobotc_webhook_processed_total") {
		t.Fatalf("expected webhook metric in output")
	}
}
