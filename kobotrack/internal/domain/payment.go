package domain

import "time"

type Payment struct {
	ID             int       `json:"id"`
	SchoolID       int       `json:"school_id"`
	PaymentID      string    `json:"payment_id"`
	TransactionRef string    `json:"transaction_ref"`
	Amount         float64   `json:"amount"`
	SenderName     string    `json:"sender_name,omitempty"`
	SenderPhone    string    `json:"sender_phone,omitempty"`
	Reference      string    `json:"reference,omitempty"`
	Provider       string    `json:"provider"`
	PaymentDate    time.Time `json:"payment_date"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	ImportBatch    string    `json:"import_batch,omitempty"`
}

type PaymentDetail struct {
	Payment
	AllocatedAmount float64 `json:"allocated_amount"`
	Remaining       float64 `json:"remaining"`
}
