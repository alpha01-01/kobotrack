package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	DBServer             string
	DBPort               string
	DBDatabase           string
	DBTrustedConnection  bool
	ServerPort           string
	CORSOrigin           string
	SentryDSN            string
	HubtelAPIKey         string
	HubtelClientID       string
	HubtelClientSecret   string
	HubtelWebhookSecret  string
	TwilioAccountSID     string
	TwilioAuthToken      string
	TwilioWhatsAppNumber string
	// Hubtel payment (MoMo) - optional; when set, parent portal can initiate payments
	HubtelPaymentCallbackURL string
	HubtelPaymentReturnURL   string
	// Session settings (minutes)
	SessionInactivityMinutes      int
	SessionCleanupIntervalMinutes int
}

func Load() *Config {
	godotenv.Load()
	// parse integers with defaults
	inactivityMin := atoiEnv("SESSION_INACTIVITY_MINUTES", 30)
	cleanupMin := atoiEnv("SESSION_CLEANUP_INTERVAL_MINUTES", 5)

	return &Config{
		DBServer:                      getEnv("DB_SERVER", "localhost\\AB3EXPRESS"),
		DBPort:                        getEnv("DB_PORT", "1433"),
		DBDatabase:                    getEnv("DB_DATABASE", "KoboTC"),
		DBTrustedConnection:           getEnv("DB_TRUSTED_CONNECTION", "true") == "true",
		ServerPort:                    getEnv("SERVER_PORT", "8080"),
		CORSOrigin:                    getEnv("CORS_ORIGIN", "http://localhost:3000"),
		SentryDSN:                     getEnv("SENTRY_DSN", ""),
		HubtelAPIKey:                  getEnv("HUBTEL_API_KEY", ""),
		HubtelClientID:                getEnv("HUBTEL_CLIENT_ID", ""),
		HubtelClientSecret:            getEnv("HUBTEL_CLIENT_SECRET", ""),
		HubtelWebhookSecret:           getEnv("HUBTEL_WEBHOOK_SECRET", ""),
		TwilioAccountSID:              getEnv("TWILIO_ACCOUNT_SID", ""),
		TwilioAuthToken:               getEnv("TWILIO_AUTH_TOKEN", ""),
		TwilioWhatsAppNumber:          getEnv("TWILIO_WHATSAPP_NUMBER", ""),
		HubtelPaymentCallbackURL:      getEnv("HUBTEL_PAYMENT_CALLBACK_URL", ""),
		HubtelPaymentReturnURL:        getEnv("HUBTEL_PAYMENT_RETURN_URL", ""),
		SessionInactivityMinutes:      inactivityMin,
		SessionCleanupIntervalMinutes: cleanupMin,
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func atoiEnv(key string, def int) int {
	s := getEnv(key, "")
	if s == "" {
		return def
	}
	if v, err := strconv.Atoi(s); err == nil {
		return v
	}
	return def
}
