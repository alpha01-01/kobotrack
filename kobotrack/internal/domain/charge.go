package domain

import "time"

type Charge struct {
	ID            int        `json:"id"`
	ChargeID      string     `json:"charge_id"`
	InvoiceNumber string     `json:"invoice_number,omitempty"`
	StudentID     int        `json:"student_id"`
	Amount        float64    `json:"amount"`
	Description   string     `json:"description"`
	Term          string     `json:"term"`
	DueDate       *time.Time `json:"due_date,omitempty"`
	Status        string     `json:"status"`
	CreatedAt     time.Time  `json:"created_at"`
}

type ChargeDetail struct {
	ID              int        `json:"id"`
	ChargeID        string     `json:"charge_id"`
	InvoiceNumber   string     `json:"invoice_number,omitempty"`
	StudentID       int        `json:"student_id"`
	StudentName     string     `json:"student_name"`
	ChargeAmount    float64    `json:"charge_amount"`
	Description     string     `json:"description"`
	Term            string     `json:"term"`
	DueDate         *time.Time `json:"due_date,omitempty"`
	Status          string     `json:"status"`
	AllocatedAmount float64    `json:"allocated_amount"`
	Balance         float64    `json:"balance"`
	CreatedAt       time.Time  `json:"created_at"`
}
