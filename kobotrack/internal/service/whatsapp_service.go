package service

import (
	"KoboTC/internal/config"
	"KoboTC/internal/repository"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

type WhatsAppService struct {
	config      *config.Config
	studentRepo *repository.StudentRepository
	ledgerRepo  *repository.LedgerRepository
	client      *http.Client
}

func NewWhatsAppService(
	cfg *config.Config,
	studentRepo *repository.StudentRepository,
	ledgerRepo *repository.LedgerRepository,
) *WhatsAppService {
	return &WhatsAppService{
		config:      cfg,
		studentRepo: studentRepo,
		ledgerRepo:  ledgerRepo,
		client:      &http.Client{},
	}
}

// ---------------------------------------------------------------------------
// Message processing
// ---------------------------------------------------------------------------

func (s *WhatsAppService) ProcessMessage(from, body string) (string, error) {
	body = strings.TrimSpace(strings.ToLower(body))
	parts := strings.Fields(body)

	if len(parts) == 0 {
		return s.getHelpMessage(), nil
	}

	switch parts[0] {
	case "balance":
		if len(parts) < 2 {
			return "Please provide a phone number: balance 0244123456", nil
		}
		return s.handleBalance(parts[1])

	case "payments":
		if len(parts) < 2 {
			return "Please provide a phone number: payments 0244123456", nil
		}
		return s.handlePayments(parts[1])

	case "help":
		return s.getHelpMessage(), nil

	default:
		return s.getHelpMessage(), nil
	}
}

func (s *WhatsAppService) handleBalance(phone string) (string, error) {
	student, err := s.studentRepo.GetByPhone(phone)
	if err != nil {
		return "Student not found for this phone number.", nil
	}

	balance, err := s.ledgerRepo.GetBalance(student.ID)
	if err != nil {
		return "Error retrieving balance. Please try again.", nil
	}

	return fmt.Sprintf(
		"Student: %s %s\nOutstanding Balance: GH₵%.2f",
		student.FirstName, student.LastName, balance,
	), nil
}

func (s *WhatsAppService) handlePayments(phone string) (string, error) {
	student, err := s.studentRepo.GetByPhone(phone)
	if err != nil {
		return "Student not found for this phone number.", nil
	}

	entries, err := s.ledgerRepo.GetEntriesByAccount(student.ID)
	if err != nil || len(entries) == 0 {
		return "No payment history found.", nil
	}

	response := fmt.Sprintf("Payment History for %s %s:\n\n", student.FirstName, student.LastName)
	count := 0
	for i := len(entries) - 1; i >= 0 && count < 5; i-- {
		entry := entries[i]
		if entry.Credit > 0 {
			response += fmt.Sprintf("GH₵%.2f - %s\n", entry.Credit, entry.CreatedAt.Format("02 Jan 2006"))
			count++
		}
	}

	if count == 0 {
		return "No payments found in history.", nil
	}

	return response, nil
}

func (s *WhatsAppService) getHelpMessage() string {
	return "Welcome to KoboTC!\n\nCommands:\n• balance [phone] - Check balance\n• payments [phone] - View recent payments\n• help - Show this message\n\nExample: balance 0244123456"
}

// ---------------------------------------------------------------------------
// Twilio send  (fixed: uses form-encoded body, checks response status)
// ---------------------------------------------------------------------------

// SendMessage sends a WhatsApp message via Twilio.
//
// Twilio's Messages API requires application/x-www-form-urlencoded bodies.
// The previous version sent JSON, which Twilio silently rejected.
func (s *WhatsAppService) SendMessage(to, message string) error {
	if s.config.TwilioAccountSID == "" || s.config.TwilioAuthToken == "" {
		return fmt.Errorf("Twilio not configured (TWILIO_ACCOUNT_SID / TWILIO_AUTH_TOKEN missing)")
	}

	// Twilio expects the "To" number prefixed with "whatsapp:"
	toNumber := to
	if !strings.HasPrefix(to, "whatsapp:") {
		toNumber = "whatsapp:" + to
	}

	// Build form payload (this is what Twilio actually accepts)
	form := url.Values{}
	form.Set("To", toNumber)
	form.Set("From", s.config.TwilioWhatsAppNumber)
	form.Set("Body", message)

	apiURL := fmt.Sprintf(
		"https://api.twilio.com/2010-04-01/Accounts/%s/Messages.json",
		s.config.TwilioAccountSID,
	)

	req, err := http.NewRequest("POST", apiURL, strings.NewReader(form.Encode()))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(s.config.TwilioAccountSID, s.config.TwilioAuthToken)

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send WhatsApp message: %w", err)
	}
	defer resp.Body.Close()

	// Read the body so we can include it in error messages
	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("Twilio returned %d: %s", resp.StatusCode, string(respBody))
	}

	return nil
}
