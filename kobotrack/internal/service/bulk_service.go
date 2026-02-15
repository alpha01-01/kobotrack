package service

import (
	"KoboTC/internal/domain"
	"encoding/csv"
	"fmt"
	"io"
	"strings"
)

type BulkService struct {
	studentService *StudentService
	chargeService  *ChargeService
}

func NewBulkService(studentService *StudentService, chargeService *ChargeService) *BulkService {
	return &BulkService{
		studentService: studentService,
		chargeService:  chargeService,
	}
}

// BulkResult tracks the results of bulk operations
type BulkResult struct {
	Total   int      `json:"total"`
	Success int      `json:"success"`
	Failed  int      `json:"failed"`
	Errors  []string `json:"errors,omitempty"`
	Details string   `json:"details"`
}

// ImportStudents imports students from CSV for the given school
// Expected format: FirstName,LastName,ParentPhone,ClassName,StudentPhone(optional)
func (s *BulkService) ImportStudents(reader io.Reader, schoolID int) (*BulkResult, error) {
	csvReader := csv.NewReader(reader)
	csvReader.TrimLeadingSpace = true

	result := &BulkResult{}

	// Read all records
	records, err := csvReader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV: %w", err)
	}

	if len(records) < 2 {
		return nil, fmt.Errorf("CSV must have at least a header row and one data row")
	}

	// Skip header row
	records = records[1:]
	result.Total = len(records)

	for i, record := range records {
		if len(record) < 4 {
			result.Failed++
			result.Errors = append(result.Errors,
				fmt.Sprintf("Row %d: insufficient columns (need at least 4)", i+2))
			continue
		}

		student := &domain.Student{
			SchoolID:    schoolID,
			FirstName:   strings.TrimSpace(record[0]),
			LastName:    strings.TrimSpace(record[1]),
			ParentPhone: strings.TrimSpace(record[2]),
			ClassName:   strings.TrimSpace(record[3]),
		}

		// Optional phone number
		if len(record) > 4 && strings.TrimSpace(record[4]) != "" {
			student.PhoneNumber = strings.TrimSpace(record[4])
		}

		// Validate required fields
		if student.FirstName == "" || student.LastName == "" ||
			student.ParentPhone == "" || student.ClassName == "" {
			result.Failed++
			result.Errors = append(result.Errors,
				fmt.Sprintf("Row %d: missing required fields", i+2))
			continue
		}

		// Create student
		if err := s.studentService.CreateStudent(student); err != nil {
			result.Failed++
			result.Errors = append(result.Errors,
				fmt.Sprintf("Row %d (%s %s): %v", i+2, student.FirstName, student.LastName, err))
			continue
		}

		result.Success++
	}

	result.Details = fmt.Sprintf("Imported %d of %d students", result.Success, result.Total)
	return result, nil
}

// ImportCharges imports charges from CSV for the given school
// Expected format: StudentID,Amount,Description,Term
// StudentID can be either the student_id (STU001) or database id (1)
func (s *BulkService) ImportCharges(reader io.Reader, schoolID int) (*BulkResult, error) {
	csvReader := csv.NewReader(reader)
	csvReader.TrimLeadingSpace = true

	result := &BulkResult{}

	// Read all records
	records, err := csvReader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV: %w", err)
	}

	if len(records) < 2 {
		return nil, fmt.Errorf("CSV must have at least a header row and one data row")
	}

	// Get all students for the school to map student_id to database id
	allStudents, err := s.studentService.ListStudents(schoolID)
	if err != nil {
		return nil, fmt.Errorf("failed to get students: %w", err)
	}

	// Create lookup map: student_id -> database id
	studentIDMap := make(map[string]int)
	for _, student := range allStudents {
		studentIDMap[strings.ToUpper(student.StudentID)] = student.ID
	}

	// Skip header row
	records = records[1:]
	result.Total = len(records)

	for i, record := range records {
		if len(record) < 4 {
			result.Failed++
			result.Errors = append(result.Errors,
				fmt.Sprintf("Row %d: insufficient columns (need 4)", i+2))
			continue
		}

		// Parse student ID - try both formats
		studentIDStr := strings.TrimSpace(strings.ToUpper(record[0]))
		var studentID int

		// First, try to find by student_id (STU001)
		if id, found := studentIDMap[studentIDStr]; found {
			studentID = id
		} else {
			// Fall back to numeric database id
			if _, err := fmt.Sscanf(studentIDStr, "%d", &studentID); err != nil {
				result.Failed++
				result.Errors = append(result.Errors,
					fmt.Sprintf("Row %d: student '%s' not found", i+2, record[0]))
				continue
			}
		}

		// Parse amount
		var amount float64
		if _, err := fmt.Sscanf(strings.TrimSpace(record[1]), "%f", &amount); err != nil {
			result.Failed++
			result.Errors = append(result.Errors,
				fmt.Sprintf("Row %d: invalid amount '%s'", i+2, record[1]))
			continue
		}

		charge := &domain.Charge{
			StudentID:   studentID,
			Amount:      amount,
			Description: strings.TrimSpace(record[2]),
			Term:        strings.TrimSpace(record[3]),
		}

		// Validate
		if charge.Amount <= 0 {
			result.Failed++
			result.Errors = append(result.Errors,
				fmt.Sprintf("Row %d: amount must be positive", i+2))
			continue
		}

		if charge.Description == "" || charge.Term == "" {
			result.Failed++
			result.Errors = append(result.Errors,
				fmt.Sprintf("Row %d: missing description or term", i+2))
			continue
		}

		// Create charge
		if err := s.chargeService.CreateCharge(charge); err != nil {
			result.Failed++
			result.Errors = append(result.Errors,
				fmt.Sprintf("Row %d (Student %d): %v", i+2, studentID, err))
			continue
		}

		result.Success++
	}

	result.Details = fmt.Sprintf("Created %d of %d charges", result.Success, result.Total)
	return result, nil
}

// BulkCreateChargesForClass creates the same charge for all students in a class (for the given school)
func (s *BulkService) BulkCreateChargesForClass(className, description, term string, amount float64, schoolID int) (*BulkResult, error) {
	result := &BulkResult{}

	// Get all students in the class for this school
	allStudents, err := s.studentService.ListStudents(schoolID)
	if err != nil {
		return nil, fmt.Errorf("failed to get students: %w", err)
	}

	// Filter by class
	var studentsInClass []domain.Student
	for _, student := range allStudents {
		if strings.EqualFold(student.ClassName, className) {
			studentsInClass = append(studentsInClass, student)
		}
	}

	if len(studentsInClass) == 0 {
		return nil, fmt.Errorf("no students found in class '%s'", className)
	}

	result.Total = len(studentsInClass)

	// Create charge for each student
	for _, student := range studentsInClass {
		charge := &domain.Charge{
			StudentID:   student.ID,
			Amount:      amount,
			Description: description,
			Term:        term,
		}

		if err := s.chargeService.CreateCharge(charge); err != nil {
			result.Failed++
			result.Errors = append(result.Errors,
				fmt.Sprintf("%s %s: %v", student.FirstName, student.LastName, err))
			continue
		}

		result.Success++
	}

	result.Details = fmt.Sprintf("Created charges for %d students in %s", result.Success, className)
	return result, nil
}

// ValidateStudentCSV validates student CSV format without importing
func (s *BulkService) ValidateStudentCSV(reader io.Reader) (*BulkResult, error) {
	csvReader := csv.NewReader(reader)
	csvReader.TrimLeadingSpace = true

	result := &BulkResult{}

	records, err := csvReader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV: %w", err)
	}

	if len(records) < 2 {
		return nil, fmt.Errorf("CSV must have at least a header row and one data row")
	}

	// Check header
	header := records[0]
	expectedHeaders := []string{"FirstName", "LastName", "ParentPhone", "ClassName"}
	for i, expected := range expectedHeaders {
		if i >= len(header) || !strings.EqualFold(strings.TrimSpace(header[i]), expected) {
			result.Errors = append(result.Errors,
				fmt.Sprintf("Header column %d: expected '%s', got '%s'", i+1, expected, header[i]))
		}
	}

	// Validate data rows
	records = records[1:]
	result.Total = len(records)

	for i, record := range records {
		if len(record) < 4 {
			result.Failed++
			result.Errors = append(result.Errors,
				fmt.Sprintf("Row %d: insufficient columns", i+2))
			continue
		}

		// Check for empty required fields
		for j := 0; j < 4; j++ {
			if strings.TrimSpace(record[j]) == "" {
				result.Failed++
				result.Errors = append(result.Errors,
					fmt.Sprintf("Row %d: column %d is empty", i+2, j+1))
				break
			}
		}

		result.Success++
	}

	result.Details = fmt.Sprintf("Validated %d rows, %d valid, %d errors", result.Total, result.Success, result.Failed)
	return result, nil
}
