package domain

import "time"

// Obligation is what is owed (charge for schools, invoice for SMEs).
type Obligation struct {
	ID             int        `json:"id"`
	AccountID      int        `json:"account_id"`
	ObligationCode string     `json:"obligation_code"`
	Amount         float64    `json:"amount"`
	Description    string     `json:"description"`
	Term           string     `json:"term,omitempty"`
	DueDate        *time.Time `json:"due_date,omitempty"`
	Status         string     `json:"status"`
	CreatedAt      time.Time  `json:"created_at"`
}

// ObligationDetail extends Obligation with account info and allocated amount.
type ObligationDetail struct {
	ID              int       `json:"id"`
	ObligationCode  string    `json:"obligation_code"`
	AccountID       int       `json:"account_id"`
	AccountName     string    `json:"account_name"`
	Amount          float64   `json:"amount"`
	Description     string    `json:"description"`
	Term            string    `json:"term,omitempty"`
	DueDate         *time.Time `json:"due_date,omitempty"`
	Status          string    `json:"status"`
	AllocatedAmount float64   `json:"allocated_amount"`
	Balance         float64   `json:"balance"`
	CreatedAt       time.Time `json:"created_at"`
}
