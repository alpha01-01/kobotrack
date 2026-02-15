package repository

import (
	"KoboTC/internal/domain"
	"database/sql"
)

type LedgerRepository struct {
	db *sql.DB
}

func NewLedgerRepository(db *sql.DB) *LedgerRepository {
	return &LedgerRepository{db: db}
}

func (r *LedgerRepository) CreateEntry(entry *domain.LedgerEntry) error {
	query := `
		INSERT INTO ledger (entry_id, entry_type, account_id, charge_id, obligation_id, payment_id, allocation_id, debit, credit, balance, description)
		OUTPUT INSERTED.id, INSERTED.created_at
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	return r.db.QueryRow(query,
		entry.EntryID, entry.EntryType, entry.AccountID,
		entry.ChargeID, entry.ChargeID, entry.PaymentID, entry.AllocationID,
		entry.Debit, entry.Credit, entry.Balance, entry.Description,
	).Scan(&entry.ID, &entry.CreatedAt)
}

func (r *LedgerRepository) GetBalance(accountID int) (float64, error) {
	var balance float64
	query := `SELECT ISNULL(SUM(debit) - SUM(credit), 0) FROM ledger WHERE account_id = ?`
	err := r.db.QueryRow(query, accountID).Scan(&balance)
	return balance, err
}

func (r *LedgerRepository) GetEntriesByAccount(accountID int) ([]domain.LedgerEntry, error) {
	query := `SELECT id, entry_id, entry_type, account_id, charge_id, payment_id, allocation_id, 
	                 debit, credit, balance, description, created_at
	          FROM ledger WHERE account_id = ? ORDER BY created_at`
	rows, err := r.db.Query(query, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []domain.LedgerEntry
	for rows.Next() {
		var e domain.LedgerEntry
		if err := rows.Scan(&e.ID, &e.EntryID, &e.EntryType, &e.AccountID,
			&e.ChargeID, &e.PaymentID, &e.AllocationID,
			&e.Debit, &e.Credit, &e.Balance, &e.Description, &e.CreatedAt); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, nil
}
