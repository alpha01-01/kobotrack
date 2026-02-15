package repository

import (
	"KoboTC/internal/domain"
	"database/sql"
	"fmt"
)

type AllocationRepository struct {
	db *sql.DB
}

func NewAllocationRepository(db *sql.DB) *AllocationRepository {
	return &AllocationRepository{db: db}
}

func (r *AllocationRepository) Create(allocation *domain.Allocation) error {
	query := `
		INSERT INTO allocations (allocation_id, payment_id, charge_id, obligation_id, amount, allocated_by)
		OUTPUT INSERTED.id, INSERTED.allocated_at
		VALUES (?, ?, ?, ?, ?, ?)
	`
	// obligation_id and charge_id are the same (obligation id)
	return r.db.QueryRow(query,
		allocation.AllocationID, allocation.PaymentID, allocation.ChargeID, allocation.ChargeID,
		allocation.Amount, allocation.AllocatedBy,
	).Scan(&allocation.ID, &allocation.AllocatedAt)
}

func (r *AllocationRepository) GetByID(id int) (*domain.Allocation, error) {
	allocation := &domain.Allocation{}
	query := `SELECT id, allocation_id, payment_id, obligation_id, amount, allocated_by, allocated_at
	          FROM allocations WHERE id = ?`
	err := r.db.QueryRow(query, id).Scan(
		&allocation.ID, &allocation.AllocationID, &allocation.PaymentID,
		&allocation.ChargeID, &allocation.Amount, &allocation.AllocatedBy,
		&allocation.AllocatedAt,
	)
	return allocation, err
}

func (r *AllocationRepository) GetByPaymentID(paymentID int) ([]domain.Allocation, error) {
	query := `SELECT id, allocation_id, payment_id, obligation_id, amount, allocated_by, allocated_at
	          FROM allocations WHERE payment_id = ?`
	rows, err := r.db.Query(query, paymentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var allocations []domain.Allocation
	for rows.Next() {
		var a domain.Allocation
		if err := rows.Scan(&a.ID, &a.AllocationID, &a.PaymentID, &a.ChargeID,
			&a.Amount, &a.AllocatedBy, &a.AllocatedAt); err != nil {
			return nil, err
		}
		allocations = append(allocations, a)
	}
	return allocations, nil
}
func (r *AllocationRepository) Delete(id int) error {
	query := `DELETE FROM allocations WHERE id = ?`
	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("allocation not found")
	}
	return nil
}

func (r *AllocationRepository) GetByChargeID(chargeID int) ([]domain.Allocation, error) {
	query := `SELECT id, allocation_id, payment_id, obligation_id, amount, allocated_by, allocated_at
	          FROM allocations WHERE obligation_id = ?`
	rows, err := r.db.Query(query, chargeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var allocations []domain.Allocation
	for rows.Next() {
		var a domain.Allocation
		if err := rows.Scan(&a.ID, &a.AllocationID, &a.PaymentID, &a.ChargeID,
			&a.Amount, &a.AllocatedBy, &a.AllocatedAt); err != nil {
			return nil, err
		}
		allocations = append(allocations, a)
	}
	return allocations, nil
}

func (r *AllocationRepository) ListParentPaymentsByStudentID(studentID int) ([]domain.ParentPaymentRecord, error) {
	query := `SELECT a.id, a.allocation_id, a.amount, a.allocated_at,
	                 p.payment_date, p.transaction_ref, p.provider,
	                 o.description, o.term
	          FROM allocations a
	          JOIN payments p ON a.payment_id = p.id
	          JOIN obligations o ON a.obligation_id = o.id
	          WHERE o.account_id = ?
	          ORDER BY p.payment_date DESC, a.allocated_at DESC`
	rows, err := r.db.Query(query, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []domain.ParentPaymentRecord
	for rows.Next() {
		var rcd domain.ParentPaymentRecord
		if err := rows.Scan(
			&rcd.AllocationDBID, &rcd.AllocationID, &rcd.Amount, &rcd.AllocatedAt,
			&rcd.PaymentDate, &rcd.TransactionRef, &rcd.Provider,
			&rcd.Description, &rcd.Term,
		); err != nil {
			return nil, err
		}
		records = append(records, rcd)
	}
	return records, nil
}
