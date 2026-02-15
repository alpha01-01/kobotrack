package repository

import (
	"KoboTC/internal/domain"
	"database/sql"
	"fmt"
)

type ChargeRepository struct {
	db *sql.DB
}

func NewChargeRepository(db *sql.DB) *ChargeRepository {
	return &ChargeRepository{db: db}
}

func (r *ChargeRepository) Create(charge *domain.Charge) error {
	query := `
		INSERT INTO obligations (account_id, obligation_code, amount, description, term, due_date, status)
		OUTPUT INSERTED.id, INSERTED.created_at
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`
	return r.db.QueryRow(query,
		charge.StudentID, charge.ChargeID, charge.Amount,
		charge.Description, charge.Term, charge.DueDate, charge.Status,
	).Scan(&charge.ID, &charge.CreatedAt)
}

func (r *ChargeRepository) GetByID(id int) (*domain.Charge, error) {
	charge := &domain.Charge{}
	var dueDate sql.NullTime
	query := `SELECT id, obligation_code, account_id, amount, description, term, due_date, status, created_at
	          FROM obligations WHERE id = ?`
	err := r.db.QueryRow(query, id).Scan(
		&charge.ID, &charge.ChargeID, &charge.StudentID, &charge.Amount,
		&charge.Description, &charge.Term, &dueDate, &charge.Status, &charge.CreatedAt,
	)
	charge.InvoiceNumber = charge.ChargeID
	if dueDate.Valid {
		charge.DueDate = &dueDate.Time
	}
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("charge not found")
	}
	return charge, err
}

func (r *ChargeRepository) GetDetailByID(id int) (*domain.ChargeDetail, error) {
	detail := &domain.ChargeDetail{}
	var dueDate sql.NullTime
	query := `SELECT
	                o.id,
	                o.obligation_code AS charge_id,
	                o.obligation_code AS invoice_number,
	                o.account_id AS student_id,
	                a.first_name + ' ' + a.last_name AS student_name,
	                o.amount AS charge_amount,
	                o.description,
	                o.term,
	                o.due_date,
	                o.status,
	                ISNULL(SUM(al.amount), 0) AS allocated_amount,
	                o.amount - ISNULL(SUM(al.amount), 0) AS balance,
	                o.created_at
	          FROM obligations o
	          INNER JOIN accounts a ON o.account_id = a.id
	          LEFT JOIN allocations al ON o.id = al.obligation_id
	          WHERE o.id = ?
	          GROUP BY o.id, o.obligation_code, o.account_id, a.first_name, a.last_name,
	                   o.amount, o.description, o.term, o.due_date, o.status, o.created_at`
	err := r.db.QueryRow(query, id).Scan(
		&detail.ID, &detail.ChargeID, &detail.InvoiceNumber, &detail.StudentID, &detail.StudentName,
		&detail.ChargeAmount, &detail.Description, &detail.Term, &dueDate, &detail.Status,
		&detail.AllocatedAmount, &detail.Balance, &detail.CreatedAt,
	)
	if dueDate.Valid {
		detail.DueDate = &dueDate.Time
	}
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("charge not found")
	}
	return detail, err
}

func (r *ChargeRepository) ListBySchool(schoolID int) ([]domain.ChargeDetail, error) {
	query := `SELECT
	                o.id,
	                o.obligation_code AS charge_id,
	                o.obligation_code AS invoice_number,
	                o.account_id AS student_id,
	                a.first_name + ' ' + a.last_name AS student_name,
	                o.amount AS charge_amount,
	                o.description,
	                o.term,
	                o.due_date,
	                o.status,
	                ISNULL(SUM(al.amount), 0) AS allocated_amount,
	                o.amount - ISNULL(SUM(al.amount), 0) AS balance,
	                o.created_at
	          FROM obligations o
	          INNER JOIN accounts a ON o.account_id = a.id
	          LEFT JOIN allocations al ON o.id = al.obligation_id
	          WHERE a.school_id = ?
	          GROUP BY o.id, o.obligation_code, o.account_id, a.first_name, a.last_name,
	                   o.amount, o.description, o.term, o.due_date, o.status, o.created_at
	          ORDER BY o.created_at DESC`
	rows, err := r.db.Query(query, schoolID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var charges []domain.ChargeDetail
	for rows.Next() {
		var c domain.ChargeDetail
		var dueDate sql.NullTime
		if err := rows.Scan(&c.ID, &c.ChargeID, &c.InvoiceNumber, &c.StudentID, &c.StudentName,
			&c.ChargeAmount, &c.Description, &c.Term, &dueDate, &c.Status,
			&c.AllocatedAmount, &c.Balance, &c.CreatedAt); err != nil {
			return nil, err
		}
		if dueDate.Valid {
			c.DueDate = &dueDate.Time
		}
		charges = append(charges, c)
	}
	return charges, nil
}

func (r *ChargeRepository) UpdateStatus(id int, status string) error {
	query := `UPDATE obligations SET status = ? WHERE id = ?`
	result, err := r.db.Exec(query, status, id)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("charge not found")
	}
	return nil
}

func (r *ChargeRepository) GetUnallocatedBySchool(schoolID int) ([]domain.ChargeDetail, error) {
	query := `SELECT
	                o.id,
	                o.obligation_code AS charge_id,
	                o.obligation_code AS invoice_number,
	                o.account_id AS student_id,
	                a.first_name + ' ' + a.last_name AS student_name,
	                o.amount AS charge_amount,
	                o.description,
	                o.term,
	                o.due_date,
	                o.status,
	                ISNULL(SUM(al.amount), 0) AS allocated_amount,
	                o.amount - ISNULL(SUM(al.amount), 0) AS balance,
	                o.created_at
	          FROM obligations o
	          INNER JOIN accounts a ON o.account_id = a.id
	          LEFT JOIN allocations al ON o.id = al.obligation_id
	          WHERE a.school_id = ? AND o.status IN ('unallocated', 'partially_allocated')
	          GROUP BY o.id, o.obligation_code, o.account_id, a.first_name, a.last_name,
	                   o.amount, o.description, o.term, o.due_date, o.status, o.created_at
	          ORDER BY o.created_at`
	rows, err := r.db.Query(query, schoolID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var charges []domain.ChargeDetail
	for rows.Next() {
		var c domain.ChargeDetail
		var dueDate sql.NullTime
		if err := rows.Scan(&c.ID, &c.ChargeID, &c.InvoiceNumber, &c.StudentID, &c.StudentName,
			&c.ChargeAmount, &c.Description, &c.Term, &dueDate, &c.Status,
			&c.AllocatedAmount, &c.Balance, &c.CreatedAt); err != nil {
			return nil, err
		}
		if dueDate.Valid {
			c.DueDate = &dueDate.Time
		}
		charges = append(charges, c)
	}
	return charges, nil
}

func (r *ChargeRepository) GetCountBySchool(schoolID int) (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM obligations o INNER JOIN accounts a ON o.account_id = a.id WHERE a.school_id = ?`
	err := r.db.QueryRow(query, schoolID).Scan(&count)
	return count, err
}

func (r *ChargeRepository) GetTotalExpectedBySchool(schoolID int) (float64, error) {
	var total float64
	query := `SELECT ISNULL(SUM(o.amount), 0) FROM obligations o INNER JOIN accounts a ON o.account_id = a.id WHERE a.school_id = ?`
	err := r.db.QueryRow(query, schoolID).Scan(&total)
	return total, err
}

func (r *ChargeRepository) GetCountAll() (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM obligations`
	err := r.db.QueryRow(query).Scan(&count)
	return count, err
}

func (r *ChargeRepository) GetTotalExpectedAll() (float64, error) {
	var total float64
	query := `SELECT ISNULL(SUM(amount), 0) FROM obligations`
	err := r.db.QueryRow(query).Scan(&total)
	return total, err
}
