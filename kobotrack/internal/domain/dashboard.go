package domain

type Dashboard struct {
	TotalExpected     float64 `json:"total_expected"`
	TotalCollected    float64 `json:"total_collected"`
	Outstanding       float64 `json:"outstanding"`
	CollectionRate    float64 `json:"collection_rate"`
	UnmatchedPayments int     `json:"unmatched_payments"`
	TotalStudents     int     `json:"total_students"`
	TotalCharges      int     `json:"total_charges"`
	TotalPayments     int     `json:"total_payments"`
}
