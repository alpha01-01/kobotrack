package repository

import (
	"KoboTC/internal/domain"
	"database/sql"
	"fmt"
)

type PaymentRepository struct {
	db *sql.DB
}

func NewPaymentRepository(db *sql.DB) *PaymentRepository {
	return &PaymentRepository{db: db}
}

func (r *PaymentRepository) Create(payment *domain.Payment) error {
	query := `
		INSERT INTO payments (school_id, payment_id, transaction_ref, amount, sender_name, sender_phone, reference, provider, payment_date, status, import_batch)
		OUTPUT INSERTED.id, INSERTED.created_at
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	return r.db.QueryRow(query,
		payment.SchoolID, payment.PaymentID, payment.TransactionRef, payment.Amount,
		payment.SenderName, payment.SenderPhone, payment.Reference,
		payment.Provider, payment.PaymentDate, payment.Status, payment.ImportBatch,
	).Scan(&payment.ID, &payment.CreatedAt)
}

func (r *PaymentRepository) GetByID(id int) (*domain.Payment, error) {
	payment := &domain.Payment{}
	var senderName, senderPhone, reference, importBatch sql.NullString

	query := `SELECT id, school_id, payment_id, transaction_ref, amount, sender_name, sender_phone, 
	                 reference, provider, payment_date, status, created_at, import_batch
	          FROM payments WHERE id = ?`
	err := r.db.QueryRow(query, id).Scan(
		&payment.ID, &payment.SchoolID, &payment.PaymentID, &payment.TransactionRef, &payment.Amount,
		&senderName, &senderPhone, &reference,
		&payment.Provider, &payment.PaymentDate, &payment.Status, &payment.CreatedAt, &importBatch,
	)

	if senderName.Valid {
		payment.SenderName = senderName.String
	}
	if senderPhone.Valid {
		payment.SenderPhone = senderPhone.String
	}
	if reference.Valid {
		payment.Reference = reference.String
	}
	if importBatch.Valid {
		payment.ImportBatch = importBatch.String
	}

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("payment not found")
	}
	return payment, err
}

func (r *PaymentRepository) GetDetailByID(id int) (*domain.PaymentDetail, error) {
	detail := &domain.PaymentDetail{}
	var senderName, senderPhone, reference sql.NullString

	query := `SELECT id, school_id, payment_id, transaction_ref, payment_amount, sender_name, sender_phone, 
	                 reference, provider, payment_date, status, allocated_amount, remaining, created_at
	          FROM vw_payment_details WHERE id = ?`
	err := r.db.QueryRow(query, id).Scan(
		&detail.ID, &detail.SchoolID, &detail.PaymentID, &detail.TransactionRef, &detail.Amount,
		&senderName, &senderPhone, &reference,
		&detail.Provider, &detail.PaymentDate, &detail.Status,
		&detail.AllocatedAmount, &detail.Remaining, &detail.CreatedAt,
	)

	if senderName.Valid {
		detail.SenderName = senderName.String
	}
	if senderPhone.Valid {
		detail.SenderPhone = senderPhone.String
	}
	if reference.Valid {
		detail.Reference = reference.String
	}

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("payment not found")
	}
	return detail, err
}

func (r *PaymentRepository) ListBySchool(schoolID int) ([]domain.PaymentDetail, error) {
	query := `SELECT id, school_id, payment_id, transaction_ref, payment_amount, sender_name, sender_phone, 
	                 reference, provider, payment_date, status, allocated_amount, remaining, created_at
	          FROM vw_payment_details WHERE school_id = ? ORDER BY payment_date DESC`
	rows, err := r.db.Query(query, schoolID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payments []domain.PaymentDetail
	for rows.Next() {
		var p domain.PaymentDetail
		var senderName, senderPhone, reference sql.NullString

		if err := rows.Scan(&p.ID, &p.SchoolID, &p.PaymentID, &p.TransactionRef, &p.Amount,
			&senderName, &senderPhone, &reference,
			&p.Provider, &p.PaymentDate,
			&p.Status, &p.AllocatedAmount, &p.Remaining, &p.CreatedAt); err != nil {
			return nil, err
		}

		if senderName.Valid {
			p.SenderName = senderName.String
		}
		if senderPhone.Valid {
			p.SenderPhone = senderPhone.String
		}
		if reference.Valid {
			p.Reference = reference.String
		}

		payments = append(payments, p)
	}
	return payments, nil
}

func (r *PaymentRepository) UpdateStatus(id int, status string) error {
	query := `UPDATE payments SET status = ? WHERE id = ?`
	result, err := r.db.Exec(query, status, id)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("payment not found")
	}
	return nil
}

// GetUnmatchedBySchool returns payments that still need reconciliation for the given school.
func (r *PaymentRepository) GetUnmatchedBySchool(schoolID int) ([]domain.PaymentDetail, error) {
	query := `SELECT id, school_id, payment_id, transaction_ref, payment_amount, sender_name, sender_phone,
	                 reference, provider, payment_date, status, allocated_amount, remaining, created_at
	          FROM vw_payment_details 
	          WHERE school_id = ? AND status IN ('unmatched', 'partially_allocated')
	          ORDER BY payment_date DESC`
	rows, err := r.db.Query(query, schoolID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payments []domain.PaymentDetail
	for rows.Next() {
		var p domain.PaymentDetail
		var senderName, senderPhone, reference sql.NullString

		if err := rows.Scan(&p.ID, &p.SchoolID, &p.PaymentID, &p.TransactionRef, &p.Amount,
			&senderName, &senderPhone, &reference,
			&p.Provider, &p.PaymentDate,
			&p.Status, &p.AllocatedAmount, &p.Remaining, &p.CreatedAt); err != nil {
			return nil, err
		}

		if senderName.Valid {
			p.SenderName = senderName.String
		}
		if senderPhone.Valid {
			p.SenderPhone = senderPhone.String
		}
		if reference.Valid {
			p.Reference = reference.String
		}

		payments = append(payments, p)
	}
	return payments, nil
}

func (r *PaymentRepository) ExistsByTransactionRef(schoolID int, ref string) (bool, error) {
	var count int
	query := `SELECT COUNT(*) FROM payments WHERE school_id = ? AND transaction_ref = ?`
	err := r.db.QueryRow(query, schoolID, ref).Scan(&count)
	return count > 0, err
}

func (r *PaymentRepository) ExistsByTransactionRefAnySchool(ref string) (bool, error) {
	var count int
	query := `SELECT COUNT(*) FROM payments WHERE transaction_ref = ?`
	err := r.db.QueryRow(query, ref).Scan(&count)
	return count > 0, err
}

// GetTotalCollected returns the true collected amount by summing allocations for the school's payments.
func (r *PaymentRepository) GetTotalCollected(schoolID int) (float64, error) {
	var total float64
	query := `SELECT ISNULL(SUM(a.amount), 0) FROM allocations a INNER JOIN payments p ON a.payment_id = p.id WHERE p.school_id = ?`
	err := r.db.QueryRow(query, schoolID).Scan(&total)
	return total, err
}

func (r *PaymentRepository) GetUnmatchedCount(schoolID int) (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM payments WHERE school_id = ? AND status = 'unmatched'`
	err := r.db.QueryRow(query, schoolID).Scan(&count)
	return count, err
}

func (r *PaymentRepository) GetCount(schoolID int) (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM payments WHERE school_id = ?`
	err := r.db.QueryRow(query, schoolID).Scan(&count)
	return count, err
}

func (r *PaymentRepository) GetTotalCollectedAll() (float64, error) {
	var total float64
	query := `SELECT ISNULL(SUM(a.amount), 0) FROM allocations a`
	err := r.db.QueryRow(query).Scan(&total)
	return total, err
}

func (r *PaymentRepository) GetUnmatchedCountAll() (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM payments WHERE status = 'unmatched'`
	err := r.db.QueryRow(query).Scan(&count)
	return count, err
}

func (r *PaymentRepository) GetCountAll() (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM payments`
	err := r.db.QueryRow(query).Scan(&count)
	return count, err
}
