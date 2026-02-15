package service

import (
	"KoboTC/internal/domain"
	"KoboTC/internal/logging"
	"KoboTC/internal/repository"
	"KoboTC/internal/sentryutil"
	"context"
	"database/sql"
	"fmt"
	"math"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type ReconciliationService struct {
	paymentRepo    *repository.PaymentRepository
	chargeRepo     *repository.ChargeRepository
	allocationRepo *repository.AllocationRepository
	ledgerRepo     *repository.LedgerRepository
	studentRepo    *repository.StudentRepository
	smsService     *SMSService
	db             *sql.DB // added: need raw *sql.DB to open transactions
}

type AutoAllocateResult struct {
	PaymentsScanned    int      `json:"payments_scanned"`
	PaymentsAllocated  int      `json:"payments_allocated"`
	AllocationsCreated int      `json:"allocations_created"`
	Errors             []string `json:"errors"`
}

func NewReconciliationService(
	paymentRepo *repository.PaymentRepository,
	chargeRepo *repository.ChargeRepository,
	allocationRepo *repository.AllocationRepository,
	ledgerRepo *repository.LedgerRepository,
	studentRepo *repository.StudentRepository,
	smsService *SMSService,
	db *sql.DB, // added parameter
) *ReconciliationService {
	return &ReconciliationService{
		paymentRepo:    paymentRepo,
		chargeRepo:     chargeRepo,
		allocationRepo: allocationRepo,
		ledgerRepo:     ledgerRepo,
		studentRepo:    studentRepo,
		smsService:     smsService,
		db:             db,
	}
}

// ---------------------------------------------------------------------------
// Matching
// ---------------------------------------------------------------------------

func (s *ReconciliationService) GetMatches(paymentID int) ([]domain.MatchSuggestion, error) {
	payment, err := s.paymentRepo.GetDetailByID(paymentID)
	if err != nil {
		sentryutil.CaptureError(err, map[string]interface{}{"fn": "GetMatches::GetDetailByID", "payment_id": paymentID})
		return nil, fmt.Errorf("failed to get payment: %w", err)
	}

	charges, err := s.chargeRepo.GetUnallocatedBySchool(payment.SchoolID)
	if err != nil {
		sentryutil.CaptureError(err, map[string]interface{}{"fn": "GetMatches::GetUnallocatedBySchool"})
		return nil, fmt.Errorf("failed to get charges: %w", err)
	}

	var suggestions []domain.MatchSuggestion
	for _, charge := range charges {
		confidence, reasoning := s.calculateMatch(payment, &charge)
		if confidence > 0 {
			suggestions = append(suggestions, domain.MatchSuggestion{
				ChargeID:   charge.ID,
				Charge:     charge,
				Confidence: confidence,
				Reasoning:  reasoning,
			})
		}
	}

	suggestions = s.sortByConfidence(suggestions)
	if len(suggestions) > 5 {
		suggestions = suggestions[:5]
	}

	return suggestions, nil
}

func (s *ReconciliationService) calculateMatch(payment *domain.PaymentDetail, charge *domain.ChargeDetail) (float64, string) {
	confidence := 0.0
	var reasons []string

	// --- Amount matching ---
	amountDiff := math.Abs(payment.Remaining - charge.Balance)
	amountRatio := 0.0
	if charge.Balance > 0 {
		amountRatio = amountDiff / charge.Balance
	}

	if amountDiff < 0.01 {
		confidence += 60
		reasons = append(reasons, "Exact amount match")
	} else if amountRatio <= 0.05 {
		confidence += 40
		reasons = append(reasons, "Amount within 5%")
	} else if amountRatio <= 0.15 {
		confidence += 20
		reasons = append(reasons, "Amount within 15%")
	}

	// --- Reference matching (highest priority) ---
	if payment.Reference != "" && charge.StudentName != "" {
		refMatch := s.matchNames(payment.Reference, charge.StudentName)
		if refMatch >= 2 {
			confidence += 50
			reasons = append(reasons, "Reference name matches student")
		} else if refMatch == 1 {
			confidence += 25
			reasons = append(reasons, "Reference partially matches student")
		}
	}

	// --- Phone matching ---
	if payment.SenderPhone != "" {
		student, err := s.studentRepo.GetByID(charge.StudentID)
		if err == nil && student.ParentPhone == payment.SenderPhone {
			confidence += 30
			reasons = append(reasons, "Phone number match")
		}
	}

	// --- Sender name matching ---
	if payment.SenderName != "" && charge.StudentName != "" {
		nameMatch := s.matchNames(payment.SenderName, charge.StudentName)
		if nameMatch >= 2 {
			confidence += 30
			reasons = append(reasons, "Sender name matches student")
		} else if nameMatch == 1 {
			confidence += 15
			reasons = append(reasons, "Sender name partially matches")
		}
	}

	// --- Partial payment bonus ---
	if payment.Remaining < charge.Balance && payment.Remaining > 0 {
		confidence += 10
		reasons = append(reasons, "Valid partial payment")
	}

	// --- Overpayment penalty ---
	if payment.Remaining > charge.Balance*1.1 {
		confidence -= 20
		reasons = append(reasons, "Possible overpayment")
	}

	reasoning := strings.Join(reasons, "; ")
	if reasoning == "" {
		reasoning = "No strong matches found"
	}

	return confidence, reasoning
}

func (s *ReconciliationService) matchNames(name1, name2 string) int {
	parts1 := strings.Fields(strings.ToLower(name1))
	parts2 := strings.Fields(strings.ToLower(name2))

	matches := 0
	for _, p1 := range parts1 {
		for _, p2 := range parts2 {
			if p1 == p2 && len(p1) > 2 {
				matches++
			}
		}
	}
	return matches
}

func (s *ReconciliationService) sortByConfidence(suggestions []domain.MatchSuggestion) []domain.MatchSuggestion {
	for i := 0; i < len(suggestions)-1; i++ {
		for j := i + 1; j < len(suggestions); j++ {
			if suggestions[j].Confidence > suggestions[i].Confidence {
				suggestions[i], suggestions[j] = suggestions[j], suggestions[i]
			}
		}
	}
	return suggestions
}

// ---------------------------------------------------------------------------
// Batch auto-allocation
// ---------------------------------------------------------------------------

func (s *ReconciliationService) AutoAllocate(schoolID int, threshold float64, maxPayments int, allocatedBy string) (*AutoAllocateResult, error) {
	if threshold <= 0 {
		threshold = 80
	}
	if allocatedBy == "" {
		allocatedBy = "system"
	}

	payments, err := s.paymentRepo.GetUnmatchedBySchool(schoolID)
	if err != nil {
		return nil, err
	}

	res := &AutoAllocateResult{}
	for _, payment := range payments {
		if maxPayments > 0 && res.PaymentsScanned >= maxPayments {
			break
		}
		res.PaymentsScanned++

		matches, err := s.GetMatches(payment.ID)
		if err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("payment %d: %v", payment.ID, err))
			continue
		}

		remaining := payment.Remaining
		allocatedForPayment := 0
		for _, match := range matches {
			if match.Confidence < threshold {
				continue
			}
			if remaining <= 0.01 {
				break
			}
			amount := math.Min(remaining, match.Charge.Balance)
			if amount <= 0.01 {
				continue
			}
			if err := s.AllocatePayment(payment.ID, match.ChargeID, amount, allocatedBy); err != nil {
				res.Errors = append(res.Errors, fmt.Sprintf("payment %d -> charge %d: %v", payment.ID, match.ChargeID, err))
				continue
			}
			res.AllocationsCreated++
			allocatedForPayment++
			remaining -= amount
		}

		if allocatedForPayment > 0 {
			res.PaymentsAllocated++
		}
	}

	return res, nil
}

// ---------------------------------------------------------------------------
// Allocation  (ATOMIC — everything inside one transaction)
// ---------------------------------------------------------------------------

func (s *ReconciliationService) AllocatePayment(paymentID, chargeID int, amount float64, allocatedBy string) error {
	// --- Pre-checks (reads, outside tx — safe and fast) ---
	payment, err := s.paymentRepo.GetDetailByID(paymentID)
	if err != nil {
		sentryutil.CaptureError(err, map[string]interface{}{"fn": "AllocatePayment::GetDetailByID", "payment_id": paymentID})
		return fmt.Errorf("failed to get payment: %w", err)
	}

	charge, err := s.chargeRepo.GetDetailByID(chargeID)
	if err != nil {
		sentryutil.CaptureError(err, map[string]interface{}{"fn": "AllocatePayment::GetDetailByID", "charge_id": chargeID})
		return fmt.Errorf("failed to get charge: %w", err)
	}

	if amount <= 0 {
		return fmt.Errorf("allocation amount must be positive")
	}
	if amount > payment.Remaining {
		return fmt.Errorf("allocation exceeds payment remaining: %.2f > %.2f", amount, payment.Remaining)
	}
	if amount > charge.Balance {
		return fmt.Errorf("allocation exceeds charge balance: %.2f > %.2f", amount, charge.Balance)
	}

	student, err := s.studentRepo.GetByID(charge.StudentID)
	if err != nil {
		sentryutil.CaptureError(err, map[string]interface{}{"fn": "AllocatePayment::GetByID", "student_id": charge.StudentID})
		return fmt.Errorf("failed to get student: %w", err)
	}

	balance, _ := s.ledgerRepo.GetBalance(student.ID)

	// --- Open transaction ---
	tx, err := s.db.BeginTx(context.Background(), &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		sentryutil.CaptureError(err, map[string]interface{}{"fn": "AllocatePayment::BeginTx"})
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	// Rollback is a no-op after Commit, so this is safe as a deferred guard.
	defer tx.Rollback()

	// 1. Insert allocation
	allocation := &domain.Allocation{
		AllocationID: fmt.Sprintf("ALLOC%s", uuid.New().String()[:8]),
		PaymentID:    paymentID,
		ChargeID:     chargeID,
		Amount:       amount,
		AllocatedBy:  allocatedBy,
	}

	err = tx.QueryRow(
		`INSERT INTO allocations (allocation_id, payment_id, charge_id, obligation_id, amount, allocated_by)
		 OUTPUT INSERTED.id, INSERTED.allocated_at
		 VALUES (?, ?, ?, ?, ?, ?)`,
		allocation.AllocationID, allocation.PaymentID, allocation.ChargeID, allocation.ChargeID,
		allocation.Amount, allocation.AllocatedBy,
	).Scan(&allocation.ID, &allocation.AllocatedAt)
	if err != nil {
		sentryutil.CaptureError(err, map[string]interface{}{"fn": "AllocatePayment::InsertAllocation", "payment_id": paymentID, "charge_id": chargeID})
		return fmt.Errorf("failed to create allocation: %w", err)
	}

	// 2. Insert ledger entry (credit = money applied)
	ledgerEntryID := fmt.Sprintf("LED%s", uuid.New().String()[:8])
	newBalance := balance - amount

	_, err = tx.Exec(
		`INSERT INTO ledger (entry_id, entry_type, account_id, charge_id, obligation_id, payment_id, allocation_id,
		                     debit, credit, balance, description)
		 VALUES (?, 'allocation', ?, ?, ?, ?, ?, 0, ?, ?, ?)`,
		ledgerEntryID, student.ID, chargeID, chargeID, paymentID, allocation.ID,
		amount, newBalance,
		fmt.Sprintf("Payment allocation: %s", payment.TransactionRef),
	)
	if err != nil {
		sentryutil.CaptureError(err, map[string]interface{}{"fn": "AllocatePayment::InsertLedger", "student_id": student.ID})
		return fmt.Errorf("failed to create ledger entry: %w", err)
	}

	// 3. Update payment status
	paymentStatus := "allocated"
	if payment.Remaining-amount > 0.01 {
		paymentStatus = "partially_allocated"
	}
	if _, err = tx.Exec(`UPDATE payments SET status = ? WHERE id = ?`, paymentStatus, paymentID); err != nil {
		sentryutil.CaptureError(err, map[string]interface{}{"fn": "AllocatePayment::UpdatePaymentStatus", "payment_id": paymentID})
		return fmt.Errorf("failed to update payment status: %w", err)
	}

	// 4. Update charge status
	chargeStatus := "allocated"
	if charge.Balance-amount > 0.01 {
		chargeStatus = "partially_allocated"
	}
	if _, err = tx.Exec(`UPDATE obligations SET status = ? WHERE id = ?`, chargeStatus, chargeID); err != nil {
		sentryutil.CaptureError(err, map[string]interface{}{"fn": "AllocatePayment::UpdateChargeStatus", "charge_id": chargeID})
		return fmt.Errorf("failed to update charge status: %w", err)
	}

	// --- Commit ---
	if err := tx.Commit(); err != nil {
		sentryutil.CaptureError(err, map[string]interface{}{"fn": "AllocatePayment::Commit", "payment_id": paymentID, "charge_id": chargeID})
		return fmt.Errorf("failed to commit allocation: %w", err)
	}

	// --- Post-commit side-effect: SMS notification (fire-and-forget) ---
	studentFullName := fmt.Sprintf("%s %s", student.FirstName, student.LastName)
	go func() {
		if err := s.smsService.SendPaymentNotification(
			student.ParentPhone, studentFullName, amount, newBalance,
		); err != nil {
			logging.Logger.Warn("SMS notification failed (allocation still succeeded)",
				zap.Error(err),
			)
		}
	}()

	return nil
}

// ---------------------------------------------------------------------------
// Unallocation  (ATOMIC — everything inside one transaction)
// ---------------------------------------------------------------------------

func (s *ReconciliationService) UnallocatePayment(allocationID int, unallocatedBy string) error {
	// --- Read the allocation (outside tx) ---
	allocation, err := s.allocationRepo.GetByID(allocationID)
	if err != nil {
		sentryutil.CaptureError(err, map[string]interface{}{"fn": "UnallocatePayment::GetAllocation", "allocation_id": allocationID})
		return fmt.Errorf("failed to get allocation: %w", err)
	}

	payment, err := s.paymentRepo.GetDetailByID(allocation.PaymentID)
	if err != nil {
		sentryutil.CaptureError(err, map[string]interface{}{"fn": "UnallocatePayment::GetPayment", "payment_id": allocation.PaymentID})
		return fmt.Errorf("failed to get payment: %w", err)
	}

	charge, err := s.chargeRepo.GetDetailByID(allocation.ChargeID)
	if err != nil {
		sentryutil.CaptureError(err, map[string]interface{}{"fn": "UnallocatePayment::GetCharge", "charge_id": allocation.ChargeID})
		return fmt.Errorf("failed to get charge: %w", err)
	}

	student, err := s.studentRepo.GetByID(charge.StudentID)
	if err != nil {
		sentryutil.CaptureError(err, map[string]interface{}{"fn": "UnallocatePayment::GetStudent", "student_id": charge.StudentID})
		return fmt.Errorf("failed to get student: %w", err)
	}

	balance, _ := s.ledgerRepo.GetBalance(student.ID)

	// --- Open transaction ---
	tx, err := s.db.BeginTx(context.Background(), &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		sentryutil.CaptureError(err, map[string]interface{}{"fn": "UnallocatePayment::BeginTx"})
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// 1. Reversal ledger entry (debit = money un-applied)
	reversalID := fmt.Sprintf("LED%s", uuid.New().String()[:8])
	newBalance := balance + allocation.Amount

	_, err = tx.Exec(
		`INSERT INTO ledger (entry_id, entry_type, account_id, charge_id, obligation_id, payment_id, allocation_id,
		                     debit, credit, balance, description)
		 VALUES (?, 'allocation', ?, ?, ?, ?, ?, ?, 0, ?, ?)`,
		reversalID, student.ID, allocation.ChargeID, allocation.ChargeID, allocation.PaymentID, allocation.ID,
		allocation.Amount, newBalance,
		fmt.Sprintf("Reversal of allocation by %s", unallocatedBy),
	)
	if err != nil {
		sentryutil.CaptureError(err, map[string]interface{}{"fn": "UnallocatePayment::InsertReversalLedger", "allocation_id": allocation.ID})
		return fmt.Errorf("failed to create reversal ledger entry: %w", err)
	}

	// 2. Delete the allocation record
	res, err := tx.Exec(`DELETE FROM allocations WHERE id = ?`, allocation.ID)
	if err != nil {
		sentryutil.CaptureError(err, map[string]interface{}{"fn": "UnallocatePayment::DeleteAllocation", "allocation_id": allocation.ID})
		return fmt.Errorf("failed to delete allocation: %w", err)
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return fmt.Errorf("allocation not found")
	}

	// 3. Recalculate payment status from remaining allocations
	var totalPaymentAlloc float64
	err = tx.QueryRow(
		`SELECT ISNULL(SUM(amount), 0) FROM allocations WHERE payment_id = ?`,
		payment.ID,
	).Scan(&totalPaymentAlloc)
	if err != nil {
		sentryutil.CaptureError(err, map[string]interface{}{"fn": "UnallocatePayment::SumPaymentAllocations", "payment_id": payment.ID})
		return fmt.Errorf("failed to sum payment allocations: %w", err)
	}
	paymentStatus := "unmatched"
	if totalPaymentAlloc > 0.01 && totalPaymentAlloc < payment.Amount {
		paymentStatus = "partially_allocated"
	} else if totalPaymentAlloc >= payment.Amount {
		paymentStatus = "allocated"
	}
	if _, err = tx.Exec(`UPDATE payments SET status = ? WHERE id = ?`, paymentStatus, payment.ID); err != nil {
		sentryutil.CaptureError(err, map[string]interface{}{"fn": "UnallocatePayment::UpdatePaymentStatus", "payment_id": payment.ID})
		return fmt.Errorf("failed to update payment status: %w", err)
	}

	// 4. Recalculate charge status from remaining allocations
	var totalChargeAlloc float64
	err = tx.QueryRow(
		`SELECT ISNULL(SUM(amount), 0) FROM allocations WHERE charge_id = ?`,
		charge.ID,
	).Scan(&totalChargeAlloc)
	if err != nil {
		sentryutil.CaptureError(err, map[string]interface{}{"fn": "UnallocatePayment::SumChargeAllocations", "charge_id": charge.ID})
		return fmt.Errorf("failed to sum charge allocations: %w", err)
	}

	chargeStatus := "unallocated"
	if totalChargeAlloc > 0.01 && totalChargeAlloc < charge.ChargeAmount {
		chargeStatus = "partially_allocated"
	} else if totalChargeAlloc >= charge.ChargeAmount {
		chargeStatus = "allocated"
	}
	if _, err = tx.Exec(`UPDATE obligations SET status = ? WHERE id = ?`, chargeStatus, charge.ID); err != nil {
		sentryutil.CaptureError(err, map[string]interface{}{"fn": "UnallocatePayment::UpdateChargeStatus", "charge_id": charge.ID})
		return fmt.Errorf("failed to update charge status: %w", err)
	}

	// --- Commit ---
	if err := tx.Commit(); err != nil {
		sentryutil.CaptureError(err, map[string]interface{}{"fn": "UnallocatePayment::Commit", "allocation_id": allocationID})
		return fmt.Errorf("failed to commit unallocation: %w", err)
	}

	return nil
}
