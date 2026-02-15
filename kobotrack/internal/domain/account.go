package domain

import "time"

// Account is the abstract entity that owes money (student for schools, customer for SMEs).
type Account struct {
	ID           int       `json:"id"`
	SchoolID     int       `json:"school_id"`
	AccountType  string    `json:"account_type"` // "student" | "customer"
	AccountCode  string    `json:"account_code"`
	FirstName    string    `json:"first_name"`
	LastName     string    `json:"last_name"`
	PhoneNumber  string    `json:"phone_number,omitempty"`
	ContactPhone string    `json:"contact_phone,omitempty"`
	ClassName    string    `json:"class_name,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// AccountBalance extends Account with ledger-derived totals.
type AccountBalance struct {
	Account
	TotalCharges  float64 `json:"total_charges"`
	TotalPayments float64 `json:"total_payments"`
	Balance       float64 `json:"balance"`
}
