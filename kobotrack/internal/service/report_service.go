package service

import (
	"KoboTC/internal/repository"
	"database/sql"
	"fmt"
	"time"
)

// ReportService provides business logic for reports
type ReportService struct {
	db             *sql.DB
	paymentRepo    *repository.PaymentRepository
	chargeRepo     *repository.ChargeRepository
	studentRepo    *repository.StudentRepository
	allocationRepo *repository.AllocationRepository
}

func NewReportService(db *sql.DB, pr *repository.PaymentRepository, cr *repository.ChargeRepository, sr *repository.StudentRepository, ar *repository.AllocationRepository) *ReportService {
	return &ReportService{db: db, paymentRepo: pr, chargeRepo: cr, studentRepo: sr, allocationRepo: ar}
}

// Payment summary
type PaymentSummaryFilters struct {
	StartDate time.Time
	EndDate   time.Time
	ClassName string
	Term      string
	SchoolID  int // 0 = no filter (legacy); >0 = scope to school
}

type PaymentSummaryRow struct {
	StudentName    string    `json:"student_name"`
	ClassName      string    `json:"class_name"`
	PaymentDate    time.Time `json:"payment_date"`
	Amount         float64   `json:"amount"`
	Provider       string    `json:"provider"`
	ChargeDesc     string    `json:"charge_description"`
	TransactionRef string    `json:"transaction_ref"`
	SenderName     string    `json:"sender_name"`
	SenderPhone    string    `json:"sender_phone"`
}

func (s *ReportService) GeneratePaymentSummary(filters PaymentSummaryFilters) ([]PaymentSummaryRow, error) {
	query := `SELECT s.first_name + ' ' + s.last_name AS full_name, s.class_name, p.payment_date, a.amount, p.provider, o.description, p.transaction_ref, p.sender_name, p.sender_phone
	FROM allocations a
	JOIN payments p ON a.payment_id = p.id
	JOIN obligations o ON a.obligation_id = o.id
	JOIN accounts s ON o.account_id = s.id
	WHERE p.payment_date BETWEEN ? AND ?`
	args := []interface{}{filters.StartDate, filters.EndDate}
	if filters.SchoolID > 0 {
		query += " AND s.school_id = ?"
		args = append(args, filters.SchoolID)
	}
	if filters.ClassName != "" {
		query += " AND s.class_name = ?"
		args = append(args, filters.ClassName)
	}
	if filters.Term != "" {
		query += " AND o.term = ?"
		args = append(args, filters.Term)
	}
	query += " ORDER BY p.payment_date DESC, s.first_name, s.last_name"

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []PaymentSummaryRow
	for rows.Next() {
		var r PaymentSummaryRow
		if err := rows.Scan(&r.StudentName, &r.ClassName, &r.PaymentDate, &r.Amount, &r.Provider, &r.ChargeDesc, &r.TransactionRef, &r.SenderName, &r.SenderPhone); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, nil
}

// Outstanding balances
type OutstandingBalanceRow struct {
	StudentID    int       `json:"student_id"`
	StudentName  string    `json:"student_name"`
	ClassName    string    `json:"class_name"`
	ParentPhone  string    `json:"parent_phone"`
	TotalCharges float64   `json:"total_charges"`
	TotalPaid    float64   `json:"total_paid"`
	Outstanding  float64   `json:"outstanding"`
	OldestCharge time.Time `json:"oldest_charge_date"`
}

func (s *ReportService) GenerateOutstandingBalances(className string, schoolID int) ([]OutstandingBalanceRow, error) {
	query := `SELECT s.id, s.first_name + ' ' + s.last_name AS full_name, s.class_name, s.contact_phone,
	COALESCE(charges.total_charges,0), COALESCE(paid.total_paid,0), COALESCE(charges.total_charges,0)-COALESCE(paid.total_paid,0), charges.oldest_charge_date
	FROM accounts s
	LEFT JOIN (
		SELECT account_id, SUM(amount) AS total_charges, MIN(created_at) AS oldest_charge_date
		FROM obligations WHERE status IN ('unallocated','partially_allocated') GROUP BY account_id
	) charges ON s.id = charges.account_id
	LEFT JOIN (
		SELECT o.account_id, SUM(a.amount) AS total_paid FROM allocations a JOIN obligations o ON a.obligation_id = o.id GROUP BY o.account_id
	) paid ON s.id = paid.account_id
	WHERE COALESCE(charges.total_charges,0)-COALESCE(paid.total_paid,0) > 0`
	args := []interface{}{}
	if schoolID > 0 {
		query += " AND s.school_id = ?"
		args = append(args, schoolID)
	}
	if className != "" {
		query += " AND s.class_name = ?"
		args = append(args, className)
	}
	query += " ORDER BY COALESCE(charges.total_charges,0)-COALESCE(paid.total_paid,0) DESC"

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []OutstandingBalanceRow
	for rows.Next() {
		var r OutstandingBalanceRow
		var oldest sql.NullTime
		if err := rows.Scan(&r.StudentID, &r.StudentName, &r.ClassName, &r.ParentPhone, &r.TotalCharges, &r.TotalPaid, &r.Outstanding, &oldest); err != nil {
			return nil, err
		}
		if oldest.Valid {
			r.OldestCharge = oldest.Time
		}
		out = append(out, r)
	}
	return out, nil
}

// Collection rate metrics
type CollectionRateMetrics struct {
	TotalChargesAmount  float64 `json:"total_charges_amount"`
	TotalCollected      float64 `json:"total_collected"`
	CollectionRate      float64 `json:"collection_rate"`
	TotalStudents       int     `json:"total_students"`
	StudentsPaidInFull  int     `json:"students_paid_in_full"`
	StudentsPartialPaid int     `json:"students_partial_paid"`
	StudentsNoPay       int     `json:"students_no_pay"`
	AverageBalance      float64 `json:"average_balance"`
}

func (s *ReportService) GetCollectionRate(term string, schoolID int) (*CollectionRateMetrics, error) {
	// total charges for term (scoped by school via accounts)
	queryTotal := `SELECT COALESCE(SUM(o.amount),0) FROM obligations o JOIN accounts s ON o.account_id = s.id WHERE o.term = ?`
	argsTotal := []interface{}{term}
	if schoolID > 0 {
		queryTotal += " AND s.school_id = ?"
		argsTotal = append(argsTotal, schoolID)
	}
	var totalCharges float64
	if err := s.db.QueryRow(queryTotal, argsTotal...).Scan(&totalCharges); err != nil {
		return nil, err
	}

	queryCollected := `SELECT COALESCE(SUM(a.amount),0) FROM allocations a JOIN obligations o ON a.obligation_id = o.id JOIN accounts s ON o.account_id = s.id WHERE o.term = ?`
	argsCollected := []interface{}{term}
	if schoolID > 0 {
		queryCollected += " AND s.school_id = ?"
		argsCollected = append(argsCollected, schoolID)
	}
	var totalCollected float64
	if err := s.db.QueryRow(queryCollected, argsCollected...).Scan(&totalCollected); err != nil {
		return nil, err
	}

	// student breakdown
	queryBreakdown := `SELECT COUNT(DISTINCT s.id) FROM accounts s LEFT JOIN obligations o ON s.id = o.account_id AND o.term = ?`
	argsBreakdown := []interface{}{term}
	if schoolID > 0 {
		queryBreakdown += " WHERE s.school_id = ?"
		argsBreakdown = append(argsBreakdown, schoolID)
	}
	var totalStudents int
	if err := s.db.QueryRow(queryBreakdown, argsBreakdown...).Scan(&totalStudents); err != nil {
		return nil, err
	}

	// counts for paid/full/partial/no
	queryCounts := `SELECT
	SUM(CASE WHEN bal = 0 THEN 1 ELSE 0 END) as paid_in_full,
	SUM(CASE WHEN bal > 0 AND bal < tot THEN 1 ELSE 0 END) as partial_paid,
	SUM(CASE WHEN bal = tot THEN 1 ELSE 0 END) as no_payment,
	AVG(bal) as avg_bal
	FROM (
		SELECT s.id, COALESCE(SUM(o.amount),0) as tot, COALESCE(SUM(a.amount),0) as paid, COALESCE(SUM(o.amount),0)-COALESCE(SUM(a.amount),0) as bal
		FROM accounts s
		LEFT JOIN obligations o ON s.id = o.account_id AND o.term = ?
		LEFT JOIN allocations a ON o.id = a.obligation_id`
	argsCounts := []interface{}{term}
	if schoolID > 0 {
		queryCounts += " WHERE s.school_id = ?"
		argsCounts = append(argsCounts, schoolID)
	}
	queryCounts += " GROUP BY s.id ) t"
	var paidInFull, partialPaid, noPayment int
	var avgBal sql.NullFloat64
	if err := s.db.QueryRow(queryCounts, argsCounts...).Scan(&paidInFull, &partialPaid, &noPayment, &avgBal); err != nil {
		return nil, err
	}

	avg := 0.0
	if avgBal.Valid {
		avg = avgBal.Float64
	}

	rate := 0.0
	if totalCharges > 0 {
		rate = (totalCollected / totalCharges) * 100
	}

	return &CollectionRateMetrics{
		TotalChargesAmount:  totalCharges,
		TotalCollected:      totalCollected,
		CollectionRate:      rate,
		TotalStudents:       totalStudents,
		StudentsPaidInFull:  paidInFull,
		StudentsPartialPaid: partialPaid,
		StudentsNoPay:       noPayment,
		AverageBalance:      avg,
	}, nil
}

// Reconciliation summary
type ReconciliationSummaryMetrics struct {
	TotalPayments          int     `json:"total_payments"`
	MatchedPayments        int     `json:"matched_payments"`
	UnmatchedPayments      int     `json:"unmatched_payments"`
	MatchRate              float64 `json:"match_rate"`
	AverageConfidenceScore float64 `json:"average_confidence_score"`
	TotalAmount            float64 `json:"total_amount"`
	MatchedAmount          float64 `json:"matched_amount"`
	UnmatchedAmount        float64 `json:"unmatched_amount"`
}

func (s *ReportService) GetReconciliationSummary(startDate, endDate time.Time, schoolID int) (*ReconciliationSummaryMetrics, error) {
	q := `SELECT COUNT(*) as total_payments,
	SUM(CASE WHEN status = 'allocated' THEN 1 ELSE 0 END) as matched_payments,
	SUM(CASE WHEN status = 'unmatched' THEN 1 ELSE 0 END) as unmatched_payments,
	SUM(amount) as total_amount,
	SUM(CASE WHEN status = 'allocated' THEN amount ELSE 0 END) as matched_amount,
	SUM(CASE WHEN status = 'unmatched' THEN amount ELSE 0 END) as unmatched_amount
	FROM payments WHERE payment_date BETWEEN ? AND ?`
	args := []interface{}{startDate, endDate}
	if schoolID > 0 {
		q += " AND school_id = ?"
		args = append(args, schoolID)
	}
	var total, matched, unmatched int
	var totalAmount, matchedAmount, unmatchedAmount float64
	if err := s.db.QueryRow(q, args...).Scan(&total, &matched, &unmatched, &totalAmount, &matchedAmount, &unmatchedAmount); err != nil {
		return nil, err
	}

	// average confidence - optional, 0 if not present (scope by school via payments)
	avgQuery := `SELECT AVG(a.confidence_score) FROM allocations a JOIN payments p ON a.payment_id = p.id WHERE a.created_at BETWEEN ? AND ?`
	avgArgs := []interface{}{startDate, endDate}
	if schoolID > 0 {
		avgQuery += " AND p.school_id = ?"
		avgArgs = append(avgArgs, schoolID)
	}
	var avgConfidence sql.NullFloat64
	if err := s.db.QueryRow(avgQuery, avgArgs...).Scan(&avgConfidence); err != nil {
		// ignore error and treat as zero
		avgConfidence = sql.NullFloat64{Float64: 0, Valid: false}
	}

	matchRate := 0.0
	if total > 0 {
		matchRate = (float64(matched) / float64(total)) * 100
	}

	avgConf := 0.0
	if avgConfidence.Valid {
		avgConf = avgConfidence.Float64
	}

	return &ReconciliationSummaryMetrics{
		TotalPayments:          total,
		MatchedPayments:        matched,
		UnmatchedPayments:      unmatched,
		MatchRate:              matchRate,
		AverageConfidenceScore: avgConf,
		TotalAmount:            totalAmount,
		MatchedAmount:          matchedAmount,
		UnmatchedAmount:        unmatchedAmount,
	}, nil
}

// Monthly collection
type MonthlyCollectionRow struct {
	Month          time.Time `json:"month"`
	GroupLabel     string    `json:"group_label"`
	TotalCollected float64   `json:"total_collected"`
}

func (s *ReportService) GenerateMonthlyCollection(startDate, endDate time.Time, groupBy string, schoolID int) ([]MonthlyCollectionRow, error) {
	groupColumn := ""
	switch groupBy {
	case "class":
		groupColumn = "s.class_name"
	case "term":
		groupColumn = "o.term"
	case "student":
		groupColumn = "s.first_name + ' ' + s.last_name"
	default:
		return nil, fmt.Errorf("invalid group_by")
	}

	query := fmt.Sprintf(`SELECT DATEFROMPARTS(YEAR(p.payment_date), MONTH(p.payment_date), 1) AS month_start,
	                 %s AS group_label, COALESCE(SUM(a.amount),0) AS total_collected
	          FROM allocations a
	          JOIN payments p ON a.payment_id = p.id
	          JOIN obligations o ON a.obligation_id = o.id
	          JOIN accounts s ON o.account_id = s.id
	          WHERE p.payment_date BETWEEN ? AND ?`, groupColumn)
	args := []interface{}{startDate, endDate}
	if schoolID > 0 {
		query += " AND s.school_id = ?"
		args = append(args, schoolID)
	}
	query += fmt.Sprintf(" GROUP BY DATEFROMPARTS(YEAR(p.payment_date), MONTH(p.payment_date), 1), %s ORDER BY DATEFROMPARTS(YEAR(p.payment_date), MONTH(p.payment_date), 1), %s", groupColumn, groupColumn)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []MonthlyCollectionRow
	for rows.Next() {
		var r MonthlyCollectionRow
		if err := rows.Scan(&r.Month, &r.GroupLabel, &r.TotalCollected); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, nil
}

// Payment trends (collections over time)
type PaymentTrendRow struct {
	Month          time.Time `json:"month"`
	TotalCollected float64   `json:"total_collected"`
}

func (s *ReportService) GeneratePaymentTrends(startDate, endDate time.Time, schoolID int) ([]PaymentTrendRow, error) {
	query := `SELECT DATEFROMPARTS(YEAR(p.payment_date), MONTH(p.payment_date), 1) AS month_start,
	                 COALESCE(SUM(a.amount),0) AS total_collected
	          FROM allocations a
	          JOIN payments p ON a.payment_id = p.id
	          WHERE p.payment_date BETWEEN ? AND ?`
	args := []interface{}{startDate, endDate}
	if schoolID > 0 {
		query += " AND p.school_id = ?"
		args = append(args, schoolID)
	}
	query += ` GROUP BY DATEFROMPARTS(YEAR(p.payment_date), MONTH(p.payment_date), 1)
	          ORDER BY DATEFROMPARTS(YEAR(p.payment_date), MONTH(p.payment_date), 1)`

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []PaymentTrendRow
	for rows.Next() {
		var r PaymentTrendRow
		if err := rows.Scan(&r.Month, &r.TotalCollected); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, nil
}
