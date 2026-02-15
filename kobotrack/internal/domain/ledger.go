package domain

import "time"

type LedgerEntry struct {
	ID           int       `json:"id"`
	EntryID      string    `json:"entry_id"`
	EntryType    string    `json:"entry_type"`
	AccountID    int       `json:"account_id"`
	ChargeID     *int      `json:"charge_id,omitempty"`
	PaymentID    *int      `json:"payment_id,omitempty"`
	AllocationID *int      `json:"allocation_id,omitempty"`
	Debit        float64   `json:"debit"`
	Credit       float64   `json:"credit"`
	Balance      float64   `json:"balance"`
	Description  string    `json:"description"`
	CreatedAt    time.Time `json:"created_at"`
}
