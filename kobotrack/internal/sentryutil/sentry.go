package sentryutil

import (
	"fmt"
	"strings"

	"github.com/getsentry/sentry-go"
)

// Init initializes Sentry with DSN. If DSN is empty, Sentry is not initialized.
// BeforeSend scrubs sensitive data (passwords, tokens) from error reports.
func Init(dsn string, environment string) error {
	if dsn == "" {
		return nil
	}

	return sentry.Init(sentry.ClientOptions{
		Dsn:              dsn,
		Environment:      environment,
		SendDefaultPII:   false, // Never send PII by default
		AttachStacktrace: true,

		// Scrub sensitive data before sending to Sentry
		BeforeSend: func(event *sentry.Event, hint *sentry.EventHint) *sentry.Event {
			// Don't send user email/identifiers
			if event.User.Email != "" {
				event.User.Email = ""
			}
			if event.User.Username != "" {
				event.User.Username = ""
			}
			if event.User.IPAddress != "" {
				event.User.IPAddress = ""
			}

			// Scrub Request headers (Authorization, Cookie, tokens)
			if event.Request != nil {
				if event.Request.Headers != nil {
					for k := range event.Request.Headers {
						lower := strings.ToLower(k)
						if strings.Contains(lower, "auth") || strings.Contains(lower, "cookie") ||
							strings.Contains(lower, "token") || strings.Contains(lower, "password") ||
							strings.Contains(lower, "secret") || strings.Contains(lower, "key") {
							event.Request.Headers[k] = "[FILTERED]"
						}
					}
				}
				event.Request.Cookies = ""
			}

			// Scrub Extra map for sensitive keys
			if event.Extra != nil {
				for k := range event.Extra {
					lower := strings.ToLower(k)
					if strings.Contains(lower, "password") || strings.Contains(lower, "token") ||
						strings.Contains(lower, "secret") || strings.Contains(lower, "key") {
						event.Extra[k] = "[FILTERED]"
					}
				}
			}

			// Scrub breadcrumb data
			for _, b := range event.Breadcrumbs {
				if b.Data != nil {
					for k := range b.Data {
						lower := strings.ToLower(k)
						if strings.Contains(lower, "password") || strings.Contains(lower, "token") ||
							strings.Contains(lower, "auth") {
							b.Data[k] = "[FILTERED]"
						}
					}
				}
			}

			return event
		},
	})
}

// Flush waits for Sentry to send pending events (call before shutdown)
func Flush() {
	sentry.Flush(2e9) // 2 second timeout
}

// CaptureError reports a handled error to Sentry with optional extra context.
// Extras should not contain raw passwords or tokens; BeforeSend will further scrub sensitive keys.
func CaptureError(err error, extras map[string]interface{}) {
	if err == nil {
		return
	}
	hub := sentry.CurrentHub().Clone()
	hub.ConfigureScope(func(scope *sentry.Scope) {
		if extras != nil {
			for k, v := range extras {
				scope.SetExtra(k, v)
			}
		}
	})
	hub.CaptureException(err)
}

// SetUserContext sets a non-PII user identifier on the current Sentry scope.
// Prefer passing numeric user IDs; do not pass raw emails or tokens.
func SetUserContext(userID int) {
	hub := sentry.CurrentHub().Clone()
	hub.ConfigureScope(func(scope *sentry.Scope) {
		scope.SetUser(sentry.User{ID: fmt.Sprintf("%d", userID)})
	})
}
