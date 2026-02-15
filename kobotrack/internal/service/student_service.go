package service

import (
	"KoboTC/internal/domain"
	"KoboTC/internal/repository"
	"fmt"

	"github.com/google/uuid"
)

type StudentService struct {
	repo       *repository.StudentRepository
	ledgerRepo *repository.LedgerRepository
}

func NewStudentService(repo *repository.StudentRepository, ledgerRepo *repository.LedgerRepository) *StudentService {
	return &StudentService{repo: repo, ledgerRepo: ledgerRepo}
}

func (s *StudentService) CreateStudent(student *domain.Student) error {
	student.StudentID = fmt.Sprintf("STU%s", uuid.New().String()[:8])
	return s.repo.Create(student)
}

func (s *StudentService) GetStudent(id int) (*domain.StudentBalance, error) {
	return s.repo.GetBalance(id)
}

func (s *StudentService) ListStudents(schoolID int) ([]domain.Student, error) {
	return s.repo.ListBySchool(schoolID)
}

func (s *StudentService) UpdateStudent(student *domain.Student) error {
	return s.repo.Update(student)
}

func (s *StudentService) DeleteStudent(id int) error {
	return s.repo.Delete(id)
}

func (s *StudentService) GetStudentByPhone(phone string) (*domain.StudentBalance, error) {
	student, err := s.repo.GetByPhone(phone)
	if err != nil {
		return nil, err
	}
	return s.repo.GetBalance(student.ID)
}

func (s *StudentService) GetStudentByIDAndParentPhone(studentID int, parentPhone string) (*domain.StudentBalance, error) {
	student, err := s.repo.GetByIDAndParentPhone(studentID, parentPhone)
	if err != nil {
		return nil, err
	}
	return s.repo.GetBalance(student.ID)
}

func (s *StudentService) ListByParentPhone(parentPhone string) ([]domain.Student, error) {
	return s.repo.ListByParentPhone(parentPhone)
}

func (s *StudentService) ListByParentPhoneAndSchool(parentPhone string, schoolID int) ([]domain.Student, error) {
	return s.repo.ListByParentPhoneAndSchool(parentPhone, schoolID)
}
