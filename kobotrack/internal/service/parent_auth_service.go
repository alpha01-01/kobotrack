package service

import (
	"KoboTC/internal/domain"
	"KoboTC/internal/repository"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type ParentAuthService struct {
	studentRepo *repository.StudentRepository
	sessionRepo *repository.ParentSessionRepository
	schoolRepo  *repository.SchoolRepository
}

func NewParentAuthService(studentRepo *repository.StudentRepository, sessionRepo *repository.ParentSessionRepository, schoolRepo *repository.SchoolRepository) *ParentAuthService {
	return &ParentAuthService{
		studentRepo: studentRepo,
		sessionRepo: sessionRepo,
		schoolRepo:  schoolRepo,
	}
}

type ParentLoginResponse struct {
	Student          *domain.Student  `json:"student"`
	Students         []domain.Student `json:"students"`
	Token            string           `json:"token"`
	OrganizationType string           `json:"organization_type"`
	OrganizationName string           `json:"organization_name"`
	OrganizationCode string           `json:"organization_code"`
}

func (s *ParentAuthService) Login(organizationCode, parentPhone, studentID string) (*ParentLoginResponse, error) {
	school, err := s.schoolRepo.GetBySchoolID(organizationCode)
	if err != nil || school == nil || !school.IsActive {
		return nil, fmt.Errorf("invalid credentials")
	}

	students, err := s.studentRepo.ListByParentPhoneAndSchool(parentPhone, school.ID)
	if err != nil || len(students) == 0 {
		return nil, fmt.Errorf("invalid credentials")
	}

	var selected *domain.Student
	if studentID != "" {
		for i := range students {
			if students[i].StudentID == studentID {
				selected = &students[i]
				break
			}
		}
		if selected == nil {
			return nil, fmt.Errorf("invalid credentials")
		}
	} else {
		selected = &students[0]
	}

	token, err := s.generateToken()
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	session := &domain.ParentSession{
		SessionID:   uuid.New().String(),
		StudentID:   selected.ID,
		ParentPhone: parentPhone,
		Token:       token,
		ExpiresAt:   time.Now().Add(24 * time.Hour),
	}

	if err := s.sessionRepo.Create(session); err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	return &ParentLoginResponse{
		Student:          selected,
		Students:         students,
		Token:            token,
		OrganizationType: school.OrganizationType,
		OrganizationName: school.Name,
		OrganizationCode: school.SchoolID,
	}, nil
}

func (s *ParentAuthService) ResolveOrganization(organizationCode string) (*domain.School, error) {
	school, err := s.schoolRepo.GetBySchoolID(organizationCode)
	if err != nil || school == nil || !school.IsActive {
		return nil, fmt.Errorf("organization not found")
	}
	return school, nil
}

func (s *ParentAuthService) ValidateToken(token string) (*domain.ParentSession, error) {
	return s.sessionRepo.GetByToken(token)
}

func (s *ParentAuthService) Logout(token string) error {
	return s.sessionRepo.DeleteByToken(token)
}

func (s *ParentAuthService) UpdateSessionLastActivityByToken(token string, t time.Time) error {
	return s.sessionRepo.UpdateLastActivityByToken(token, t)
}

func (s *ParentAuthService) generateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}
