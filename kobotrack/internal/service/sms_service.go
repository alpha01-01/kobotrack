package service

import (
	"KoboTC/internal/config"
	"KoboTC/internal/logging"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"go.uber.org/zap"
)

type SMSService struct {
	config *config.Config
	client *http.Client
}

func NewSMSService(cfg *config.Config) *SMSService {
	return &SMSService{
		config: cfg,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

type HubtelSMSRequest struct {
	From    string `json:"From"`
	To      string `json:"To"`
	Content string `json:"Content"`
}

type HubtelSMSResponse struct {
	Status       string `json:"Status"`
	MessageId    string `json:"MessageId"`
	Rate         int    `json:"Rate"`
	NetworkId    string `json:"NetworkId"`
	ResponseCode string `json:"ResponseCode"`
}

func (s *SMSService) SendPaymentNotification(phone, studentName string, amount, balance float64) error {
	// Skip if Hubtel not configured (development mode)
	if s.config.HubtelClientID == "" || s.config.HubtelClientSecret == "" {
		logging.Logger.Info("SMS not configured - would send",
			zap.String("phone", phone),
			zap.String("student_name", studentName),
			zap.Float64("amount", amount),
			zap.Float64("balance", balance),
		)
		return nil
	}

	// Format message
	message := fmt.Sprintf(
		"Payment of GH₵%.2f received for %s. Balance: GH₵%.2f. Thank you! - KoboTC",
		amount, studentName, balance,
	)

	// Ensure phone number is in correct format (start with 0 or +233)
	formattedPhone := s.formatPhoneNumber(phone)

	payload := HubtelSMSRequest{
		From:    "KoboTC",
		To:      formattedPhone,
		Content: message,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal SMS payload: %w", err)
	}

	req, err := http.NewRequest("POST", "https://devapi.hubtel.com/v2/messages/send", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create SMS request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth(s.config.HubtelClientID, s.config.HubtelClientSecret)

	logging.Logger.Info("Sending SMS",
		zap.String("phone", formattedPhone),
		zap.String("message", message),
	)

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send SMS request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		var errorBody bytes.Buffer
		errorBody.ReadFrom(resp.Body)
		return fmt.Errorf("SMS sending failed with status %d: %s", resp.StatusCode, errorBody.String())
	}

	// Parse response
	var smsResponse HubtelSMSResponse
	if err := json.NewDecoder(resp.Body).Decode(&smsResponse); err != nil {
		logging.Logger.Warn("SMS sent but failed to parse response",
			zap.Error(err),
		)
		return nil // Don't fail allocation if we can't parse response
	}

	logging.Logger.Info("SMS sent successfully",
		zap.String("message_id", smsResponse.MessageId),
		zap.String("status", smsResponse.Status),
	)
	return nil
}

// formatPhoneNumber ensures phone number is in correct format for Ghana
func (s *SMSService) formatPhoneNumber(phone string) string {
	// Remove spaces and special characters
	phone = cleanPhone(phone)

	// If starts with +233, keep it
	if len(phone) >= 4 && phone[:4] == "+233" {
		return phone
	}

	// If starts with 233, add +
	if len(phone) >= 3 && phone[:3] == "233" {
		return "+" + phone
	}

	// If starts with 0, replace with +233
	if len(phone) > 0 && phone[0] == '0' {
		return "+233" + phone[1:]
	}

	// Otherwise, assume it's missing country code
	return "+233" + phone
}

func cleanPhone(phone string) string {
	cleaned := ""
	for _, char := range phone {
		if char >= '0' && char <= '9' || char == '+' {
			cleaned += string(char)
		}
	}
	return cleaned
}

// SendBulkSMS sends SMS to multiple recipients (for future use)
func (s *SMSService) SendBulkSMS(recipients []string, message string) error {
	if s.config.HubtelClientID == "" || s.config.HubtelClientSecret == "" {
		logging.Logger.Info("SMS not configured - would send bulk SMS",
			zap.Int("recipients", len(recipients)),
		)
		return nil
	}

	successCount := 0
	failCount := 0

	for _, phone := range recipients {
		if err := s.sendGenericSMS(phone, message); err != nil {
			logging.Logger.Warn("Failed to send SMS",
				zap.String("phone", phone),
				zap.Error(err),
			)
			failCount++
		} else {
			successCount++
		}

		// Small delay to avoid rate limiting
		time.Sleep(100 * time.Millisecond)
	}

	logging.Logger.Info("Bulk SMS completed",
		zap.Int("sent", successCount),
		zap.Int("failed", failCount),
	)
	return nil
}

func (s *SMSService) sendGenericSMS(phone, message string) error {
	formattedPhone := s.formatPhoneNumber(phone)

	payload := HubtelSMSRequest{
		From:    "KoboTC",
		To:      formattedPhone,
		Content: message,
	}

	jsonData, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", "https://devapi.hubtel.com/v2/messages/send", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth(s.config.HubtelClientID, s.config.HubtelClientSecret)

	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("SMS failed with status: %d", resp.StatusCode)
	}

	return nil
}
