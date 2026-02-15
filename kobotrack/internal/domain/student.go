package domain

import "time"

type Student struct {
	ID          int       `json:"id"`
	SchoolID    int       `json:"school_id"`
	StudentID   string    `json:"student_id"`
	FirstName   string    `json:"first_name"`
	LastName    string    `json:"last_name"`
	PhoneNumber string    `json:"phone_number,omitempty"`
	ParentPhone string    `json:"parent_phone"`
	ClassName   string    `json:"class_name"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type StudentBalance struct {
	Student
	TotalCharges  float64 `json:"total_charges"`
	TotalPayments float64 `json:"total_payments"`
	Balance       float64 `json:"balance"`
}
