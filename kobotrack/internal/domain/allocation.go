package domain

import "time"

type Allocation struct {
	ID           int       `json:"id"`
	AllocationID string    `json:"allocation_id"`
	PaymentID    int       `json:"payment_id"`
	ChargeID     int       `json:"charge_id"`
	Amount       float64   `json:"amount"`
	AllocatedBy  string    `json:"allocated_by"`
	AllocatedAt  time.Time `json:"allocated_at"`
}

type MatchSuggestion struct {
	ChargeID   int          `json:"charge_id"`
	Charge     ChargeDetail `json:"charge"`
	Confidence float64      `json:"confidence"`
	Reasoning  string       `json:"reasoning"`
}
