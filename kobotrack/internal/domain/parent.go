package domain

import "time"

// ParentSession represents a parent portal session.
type ParentSession struct {
	ID           int       `json:"id"`
	SessionID    string    `json:"session_id"`
	StudentID    int       `json:"student_id"`
	ParentPhone  string    `json:"parent_phone"`
	Token        string    `json:"token"`
	ExpiresAt    time.Time `json:"expires_at"`
	LastActivity time.Time `json:"last_activity"`
	CreatedAt    time.Time `json:"created_at"`
}

// ParentPaymentRecord is a parent-facing payment history row.
type ParentPaymentRecord struct {
	AllocationDBID int       `json:"allocation_db_id"`
	AllocationID  string    `json:"allocation_id"`
	Amount        float64   `json:"amount"`
	AllocatedAt   time.Time `json:"allocated_at"`
	PaymentDate   time.Time `json:"payment_date"`
	TransactionRef string   `json:"transaction_ref"`
	Provider      string    `json:"provider"`
	Description   string    `json:"description"`
	Term          string    `json:"term"`
}
