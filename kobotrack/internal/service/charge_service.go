package service

import (
	"KoboTC/internal/domain"
	"KoboTC/internal/repository"
	"fmt"

	"github.com/google/uuid"
)

type ChargeService struct {
	repo        *repository.ChargeRepository
	ledgerRepo  *repository.LedgerRepository
	studentRepo *repository.StudentRepository
}

func NewChargeService(
	repo *repository.ChargeRepository,
	ledgerRepo *repository.LedgerRepository,
	studentRepo *repository.StudentRepository,
) *ChargeService {
	return &ChargeService{
		repo:        repo,
		ledgerRepo:  ledgerRepo,
		studentRepo: studentRepo,
	}
}

func (s *ChargeService) CreateCharge(charge *domain.Charge) error {
	if charge.ChargeID == "" {
		if charge.InvoiceNumber != "" {
			charge.ChargeID = charge.InvoiceNumber
		} else {
			charge.ChargeID = fmt.Sprintf("CHG%s", uuid.New().String()[:8])
		}
	}
	if charge.InvoiceNumber == "" {
		charge.InvoiceNumber = charge.ChargeID
	}
	charge.Status = "unallocated"

	if err := s.repo.Create(charge); err != nil {
		return err
	}

	balance, err := s.ledgerRepo.GetBalance(charge.StudentID)
	if err != nil {
		balance = 0
	}

	entry := &domain.LedgerEntry{
		EntryID:     fmt.Sprintf("LED%s", uuid.New().String()[:8]),
		EntryType:   "charge",
		AccountID:   charge.StudentID,
		ChargeID:    &charge.ID,
		Debit:       charge.Amount,
		Credit:      0,
		Balance:     balance + charge.Amount,
		Description: charge.Description,
	}

	return s.ledgerRepo.CreateEntry(entry)
}

func (s *ChargeService) GetCharge(id int) (*domain.ChargeDetail, error) {
	return s.repo.GetDetailByID(id)
}

func (s *ChargeService) ListCharges(schoolID int) ([]domain.ChargeDetail, error) {
	return s.repo.ListBySchool(schoolID)
}

func (s *ChargeService) BulkCreateCharges(charges []domain.Charge) error {
	for i := range charges {
		if err := s.CreateCharge(&charges[i]); err != nil {
			return fmt.Errorf("failed to create charge %d: %w", i, err)
		}
	}
	return nil
}
