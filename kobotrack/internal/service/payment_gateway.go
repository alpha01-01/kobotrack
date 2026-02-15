package service

import (
	"KoboTC/internal/config"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// PaymentGatewayService initiates mobile money payments via Hubtel (or similar).
type PaymentGatewayService struct {
	cfg    *config.Config
	client *http.Client
}

func NewPaymentGatewayService(cfg *config.Config) *PaymentGatewayService {
	return &PaymentGatewayService{
		cfg:    cfg,
		client: &http.Client{Timeout: 15 * time.Second},
	}
}

// InitiatePaymentRequest is the input for initiating a parent payment.
type InitiatePaymentRequest struct {
	Amount        float64
	Reference     string
	Description   string
	CustomerMobile string // parent phone for pre-fill / notifications
}

// InitiatePaymentResponse is returned when a payment is successfully initiated.
type InitiatePaymentResponse struct {
	CheckoutURL   string `json:"checkout_url"`
	Reference     string `json:"reference"`
	TransactionID string `json:"transaction_id,omitempty"`
}

// IsConfigured returns true if the gateway can be used (Hubtel credentials + callback URL).
func (s *PaymentGatewayService) IsConfigured() bool {
	return s.cfg.HubtelClientID != "" &&
		s.cfg.HubtelClientSecret != "" &&
		s.cfg.HubtelPaymentCallbackURL != ""
}

// InitiatePayment creates an invoice/checkout with Hubtel and returns the URL for the parent to complete payment.
// When Hubtel is not configured, returns an error with a clear message.
func (s *PaymentGatewayService) InitiatePayment(req InitiatePaymentRequest) (*InitiatePaymentResponse, error) {
	if !s.IsConfigured() {
		return nil, fmt.Errorf("payment gateway not configured: set HUBTEL_CLIENT_ID, HUBTEL_CLIENT_SECRET, and HUBTEL_PAYMENT_CALLBACK_URL")
	}
	if req.Amount <= 0 {
		return nil, fmt.Errorf("amount must be positive")
	}
	if req.Reference == "" {
		req.Reference = fmt.Sprintf("KOBOP-%d", time.Now().Unix())
	}

	// Normalize mobile to 233XXXXXXXX for Ghana
	mobile := strings.TrimSpace(req.CustomerMobile)
	if strings.HasPrefix(mobile, "0") {
		mobile = "233" + mobile[1:]
	} else if !strings.HasPrefix(mobile, "233") {
		mobile = "233" + mobile
	}

	returnURL := s.cfg.HubtelPaymentReturnURL
	if returnURL == "" {
		returnURL = strings.TrimSuffix(s.cfg.HubtelPaymentCallbackURL, "/") + "/return"
	}

	// Hubtel Online Checkout API (typical structure; verify against latest Hubtel docs)
	body := map[string]interface{}{
		"totalAmount":       req.Amount,
		"description":       req.Description,
		"callbackUrl":      s.cfg.HubtelPaymentCallbackURL,
		"returnUrl":        returnURL,
		"clientReference": req.Reference,
	}
	if mobile != "" {
		body["customerMobileNumber"] = mobile
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("payment request encode: %w", err)
	}

	apiURL := "https://api.hubtel.com/v1/merchantaccount/onlinecheckout/invoice/create"
	httpReq, err := http.NewRequest("POST", apiURL, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("payment request: %w", err)
	}

	auth := base64.StdEncoding.EncodeToString([]byte(s.cfg.HubtelClientID + ":" + s.cfg.HubtelClientSecret))
	httpReq.Header.Set("Authorization", "Basic "+auth)
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("payment gateway request: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("payment gateway returned %d: %s", resp.StatusCode, string(respBody))
	}

	var result struct {
		ResponseCode string `json:"responseCode"`
		Message     string `json:"message"`
		Data        struct {
			CheckoutRedirectURL string `json:"checkoutRedirectUrl"`
			TransactionID       string `json:"transactionId"`
		} `json:"data"`
	}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("payment gateway response: %w", err)
	}

	if result.ResponseCode != "0000" && result.Data.CheckoutRedirectURL == "" {
		return nil, fmt.Errorf("payment gateway: %s", result.Message)
	}

	return &InitiatePaymentResponse{
		CheckoutURL:   result.Data.CheckoutRedirectURL,
		Reference:     req.Reference,
		TransactionID: result.Data.TransactionID,
	}, nil
}
