package service

import (
	"KoboTC/internal/domain"
	"KoboTC/internal/repository"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

type ImportService struct {
	paymentRepo *repository.PaymentRepository
}

func NewImportService(paymentRepo *repository.PaymentRepository) *ImportService {
	return &ImportService{paymentRepo: paymentRepo}
}

type ImportProgress struct {
	Total     int `json:"total"`
	Processed int `json:"processed"`
	Imported  int `json:"imported"`
	Skipped   int `json:"skipped"`
	Failed    int `json:"failed"`
}

func (s *ImportService) ImportMTNMoMo(reader io.Reader, schoolID int) (*ImportProgress, error) {
	return s.importCSV(reader, "MTN", schoolID, s.parseMTNRow)
}

func (s *ImportService) ImportVodafoneCash(reader io.Reader, schoolID int) (*ImportProgress, error) {
	return s.importCSV(reader, "VODAFONE", schoolID, s.parseVodafoneRow)
}

func (s *ImportService) ImportAirtelTigo(reader io.Reader, schoolID int) (*ImportProgress, error) {
	return s.importCSV(reader, "AIRTELTIGO", schoolID, s.parseAirtelTigoRow)
}

func (s *ImportService) importCSV(reader io.Reader, provider string, schoolID int, parser func([]string) (*domain.Payment, error)) (*ImportProgress, error) {
	csvReader := csv.NewReader(reader)
	batchID := uuid.New().String()[:8]

	progress := &ImportProgress{}

	records, err := csvReader.ReadAll()
	if err != nil {
		return nil, err
	}

	progress.Total = len(records) - 1

	for i, record := range records {
		if i == 0 {
			continue
		}

		progress.Processed++

		payment, err := parser(record)
		if err != nil {
			progress.Failed++
			continue
		}

		payment.SchoolID = schoolID
		payment.Provider = provider
		payment.ImportBatch = batchID

		exists, _ := s.paymentRepo.ExistsByTransactionRef(schoolID, payment.TransactionRef)
		if exists {
			progress.Skipped++
			continue
		}

		payment.PaymentID = fmt.Sprintf("PAY%s", uuid.New().String()[:8])
		payment.Status = "unmatched"

		if err := s.paymentRepo.Create(payment); err != nil {
			progress.Failed++
			continue
		}

		progress.Imported++
	}

	return progress, nil
}

func (s *ImportService) parseMTNRow(record []string) (*domain.Payment, error) {
	// Now expecting 6 columns: TransactionRef, SenderName, Amount, DateTime, SenderPhone, Reference
	if len(record) < 6 {
		return nil, fmt.Errorf("invalid MTN MoMo format: expected 6 columns, got %d", len(record))
	}

	amount, err := strconv.ParseFloat(strings.TrimSpace(record[2]), 64)
	if err != nil {
		return nil, fmt.Errorf("invalid amount: %w", err)
	}

	dateStr := strings.TrimSpace(record[3])
	var paymentDate time.Time

	formats := []string{
		"2006-01-02 15:04:05",
		"2006-01-02",
		"02/01/2006 15:04",
		"02/01/2006",
	}

	for _, format := range formats {
		paymentDate, err = time.Parse(format, dateStr)
		if err == nil {
			break
		}
	}

	if err != nil {
		paymentDate = time.Now()
	}

	return &domain.Payment{
		TransactionRef: strings.TrimSpace(record[0]),
		SenderName:     strings.TrimSpace(record[1]),
		Amount:         amount,
		PaymentDate:    paymentDate,
		SenderPhone:    strings.TrimSpace(record[4]),
		Reference:      strings.TrimSpace(record[5]),
	}, nil
}

func (s *ImportService) parseVodafoneRow(record []string) (*domain.Payment, error) {
	// Vodafone format: Ref, DateTime, Name, Amount, Phone, Reference
	if len(record) < 6 {
		return nil, fmt.Errorf("invalid Vodafone Cash format: expected 6 columns, got %d", len(record))
	}

	amount, err := strconv.ParseFloat(strings.TrimSpace(record[3]), 64)
	if err != nil {
		return nil, fmt.Errorf("invalid amount: %w", err)
	}

	dateStr := strings.TrimSpace(record[1])
	var paymentDate time.Time

	formats := []string{
		"02/01/2006 15:04",
		"2006-01-02 15:04:05",
		"2006-01-02",
	}

	for _, format := range formats {
		paymentDate, err = time.Parse(format, dateStr)
		if err == nil {
			break
		}
	}

	if err != nil {
		paymentDate = time.Now()
	}

	return &domain.Payment{
		TransactionRef: strings.TrimSpace(record[0]),
		PaymentDate:    paymentDate,
		SenderName:     strings.TrimSpace(record[2]),
		Amount:         amount,
		SenderPhone:    strings.TrimSpace(record[4]),
		Reference:      strings.TrimSpace(record[5]),
	}, nil
}

func (s *ImportService) parseAirtelTigoRow(record []string) (*domain.Payment, error) {
	// AirtelTigo format: Ref, Date, Amount, Name, Phone, Reference
	if len(record) < 6 {
		return nil, fmt.Errorf("invalid AirtelTigo format: expected 6 columns, got %d", len(record))
	}

	amount, err := strconv.ParseFloat(strings.TrimSpace(record[2]), 64)
	if err != nil {
		return nil, fmt.Errorf("invalid amount: %w", err)
	}

	dateStr := strings.TrimSpace(record[1])
	var paymentDate time.Time

	formats := []string{
		"2006-01-02",
		"2006-01-02 15:04:05",
		"02/01/2006",
	}

	for _, format := range formats {
		paymentDate, err = time.Parse(format, dateStr)
		if err == nil {
			break
		}
	}

	if err != nil {
		paymentDate = time.Now()
	}

	return &domain.Payment{
		TransactionRef: strings.TrimSpace(record[0]),
		PaymentDate:    paymentDate,
		Amount:         amount,
		SenderName:     strings.TrimSpace(record[3]),
		SenderPhone:    strings.TrimSpace(record[4]),
		Reference:      strings.TrimSpace(record[5]),
	}, nil
}
