package service

import (
	"KoboTC/internal/domain"
	"KoboTC/internal/repository"
	"fmt"

	"github.com/google/uuid"
)

type SchoolService struct {
	repo *repository.SchoolRepository
}

func NewSchoolService(repo *repository.SchoolRepository) *SchoolService {
	return &SchoolService{repo: repo}
}

func (s *SchoolService) GetByID(id int) (*domain.School, error) {
	return s.repo.GetByID(id)
}

func (s *SchoolService) GetBySchoolID(schoolID string) (*domain.School, error) {
	return s.repo.GetBySchoolID(schoolID)
}

func (s *SchoolService) List(activeOnly bool) ([]domain.School, error) {
	return s.repo.List(activeOnly)
}

func (s *SchoolService) Create(school *domain.School) error {
	if school.SchoolID == "" {
		school.SchoolID = "SCH" + uuid.New().String()[:8]
	}
	return s.repo.Create(school)
}

func (s *SchoolService) Update(school *domain.School) error {
	if school.ID == 0 {
		return fmt.Errorf("school id required")
	}
	return s.repo.Update(school)
}
