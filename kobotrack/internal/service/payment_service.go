package service

import (
	"KoboTC/internal/domain"
	"KoboTC/internal/repository"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

type PaymentService struct {
	repo *repository.PaymentRepository
}

func NewPaymentService(repo *repository.PaymentRepository) *PaymentService {
	return &PaymentService{repo: repo}
}

func (s *PaymentService) GetPayment(id int) (*domain.PaymentDetail, error) {
	return s.repo.GetDetailByID(id)
}

func (s *PaymentService) ListPayments(schoolID int) ([]domain.PaymentDetail, error) {
	return s.repo.ListBySchool(schoolID)
}

func (s *PaymentService) CreatePayment(payment *domain.Payment) error {
	exists, err := s.repo.ExistsByTransactionRef(payment.SchoolID, payment.TransactionRef)
	if err != nil {
		return err
	}
	if exists {
		return nil
	}

	payment.PaymentID = fmt.Sprintf("PAY%s", uuid.New().String()[:8])
	payment.Status = "unmatched"
	if err := s.repo.Create(payment); err != nil {
		// Replay/race-safe behavior for webhook and imports:
		// if another worker inserted the same transaction_ref first, treat as success.
		if isDuplicateKeyError(err) {
			return nil
		}
		return err
	}
	return nil
}

func (s *PaymentService) ExistsByTransactionRefAnySchool(ref string) (bool, error) {
	return s.repo.ExistsByTransactionRefAnySchool(ref)
}

func isDuplicateKeyError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate key") ||
		strings.Contains(msg, "unique key") ||
		strings.Contains(msg, "violation of unique")
}
