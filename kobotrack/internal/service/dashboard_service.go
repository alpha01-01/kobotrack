package service

import (
	"KoboTC/internal/domain"
	"KoboTC/internal/repository"
)

type DashboardService struct {
	chargeRepo  *repository.ChargeRepository
	paymentRepo *repository.PaymentRepository
	ledgerRepo  *repository.LedgerRepository
	studentRepo *repository.StudentRepository
}

func NewDashboardService(
	chargeRepo *repository.ChargeRepository,
	paymentRepo *repository.PaymentRepository,
	ledgerRepo *repository.LedgerRepository,
	studentRepo *repository.StudentRepository,
) *DashboardService {
	return &DashboardService{
		chargeRepo:  chargeRepo,
		paymentRepo: paymentRepo,
		ledgerRepo:  ledgerRepo,
		studentRepo: studentRepo,
	}
}

func (s *DashboardService) GetDashboard(schoolID int) (*domain.Dashboard, error) {
	dashboard := &domain.Dashboard{}

	var (
		totalExpected, totalCollected float64
		unmatchedCount, chargeCount   int
		paymentCount, studentCount    int
		err                           error
	)

	if schoolID > 0 {
		totalExpected, err = s.chargeRepo.GetTotalExpectedBySchool(schoolID)
		if err != nil {
			return nil, err
		}
		totalCollected, err = s.paymentRepo.GetTotalCollected(schoolID)
		if err != nil {
			return nil, err
		}
		unmatchedCount, err = s.paymentRepo.GetUnmatchedCount(schoolID)
		if err != nil {
			return nil, err
		}
		chargeCount, err = s.chargeRepo.GetCountBySchool(schoolID)
		if err != nil {
			return nil, err
		}
		paymentCount, err = s.paymentRepo.GetCount(schoolID)
		if err != nil {
			return nil, err
		}
		studentCount, err = s.studentRepo.GetCountBySchool(schoolID)
		if err != nil {
			return nil, err
		}
	} else {
		totalExpected, err = s.chargeRepo.GetTotalExpectedAll()
		if err != nil {
			return nil, err
		}
		totalCollected, err = s.paymentRepo.GetTotalCollectedAll()
		if err != nil {
			return nil, err
		}
		unmatchedCount, err = s.paymentRepo.GetUnmatchedCountAll()
		if err != nil {
			return nil, err
		}
		chargeCount, err = s.chargeRepo.GetCountAll()
		if err != nil {
			return nil, err
		}
		paymentCount, err = s.paymentRepo.GetCountAll()
		if err != nil {
			return nil, err
		}
		studentCount, err = s.studentRepo.GetCountAll()
		if err != nil {
			return nil, err
		}
	}

	dashboard.TotalExpected = totalExpected
	dashboard.TotalCollected = totalCollected
	dashboard.Outstanding = totalExpected - totalCollected
	dashboard.UnmatchedPayments = unmatchedCount
	dashboard.TotalCharges = chargeCount
	dashboard.TotalPayments = paymentCount
	dashboard.TotalStudents = studentCount

	if totalExpected > 0 {
		dashboard.CollectionRate = (totalCollected / totalExpected) * 100
	}

	return dashboard, nil
}
