package repository

import (
	"KoboTC/internal/domain"
	"database/sql"
	"fmt"
)

type SchoolRepository struct {
	db *sql.DB
}

func NewSchoolRepository(db *sql.DB) *SchoolRepository {
	return &SchoolRepository{db: db}
}

func (r *SchoolRepository) Create(school *domain.School) error {
	orgType := school.OrganizationType
	if orgType == "" {
		orgType = "school"
	}
	query := `
		INSERT INTO schools (school_id, name, short_name, address, phone, organization_type, logo_url, primary_color, secondary_color, is_active)
		OUTPUT INSERTED.id, INSERTED.created_at, INSERTED.updated_at
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	return r.db.QueryRow(query,
		school.SchoolID, school.Name, school.ShortName, school.Address, school.Phone, orgType, school.LogoURL, school.PrimaryColor, school.SecondaryColor, school.IsActive,
	).Scan(&school.ID, &school.CreatedAt, &school.UpdatedAt)
}

func (r *SchoolRepository) GetByID(id int) (*domain.School, error) {
	school := &domain.School{}
	var shortName, address, phone, logoURL, primaryColor, secondaryColor sql.NullString
	query := `SELECT id, school_id, name, short_name, address, phone, 
	          ISNULL(organization_type, 'school'), logo_url, primary_color, secondary_color, is_active, created_at, updated_at
	          FROM schools WHERE id = ?`
	err := r.db.QueryRow(query, id).Scan(
		&school.ID, &school.SchoolID, &school.Name,
		&shortName, &address, &phone,
		&school.OrganizationType, &logoURL, &primaryColor, &secondaryColor, &school.IsActive, &school.CreatedAt, &school.UpdatedAt,
	)
	if shortName.Valid {
		school.ShortName = shortName.String
	}
	if address.Valid {
		school.Address = address.String
	}
	if phone.Valid {
		school.Phone = phone.String
	}
	if logoURL.Valid {
		school.LogoURL = logoURL.String
	}
	if primaryColor.Valid {
		school.PrimaryColor = primaryColor.String
	}
	if secondaryColor.Valid {
		school.SecondaryColor = secondaryColor.String
	}
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("school not found")
	}
	return school, err
}

func (r *SchoolRepository) GetBySchoolID(schoolID string) (*domain.School, error) {
	school := &domain.School{}
	var shortName, address, phone, logoURL, primaryColor, secondaryColor sql.NullString
	query := `SELECT id, school_id, name, short_name, address, phone,
	          ISNULL(organization_type, 'school'), logo_url, primary_color, secondary_color, is_active, created_at, updated_at
	          FROM schools WHERE school_id = ?`
	err := r.db.QueryRow(query, schoolID).Scan(
		&school.ID, &school.SchoolID, &school.Name,
		&shortName, &address, &phone,
		&school.OrganizationType, &logoURL, &primaryColor, &secondaryColor, &school.IsActive, &school.CreatedAt, &school.UpdatedAt,
	)
	if shortName.Valid {
		school.ShortName = shortName.String
	}
	if address.Valid {
		school.Address = address.String
	}
	if phone.Valid {
		school.Phone = phone.String
	}
	if logoURL.Valid {
		school.LogoURL = logoURL.String
	}
	if primaryColor.Valid {
		school.PrimaryColor = primaryColor.String
	}
	if secondaryColor.Valid {
		school.SecondaryColor = secondaryColor.String
	}
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("school not found")
	}
	return school, err
}

func (r *SchoolRepository) List(activeOnly bool) ([]domain.School, error) {
	query := `SELECT id, school_id, name, short_name, address, phone,
	          ISNULL(organization_type, 'school'), logo_url, primary_color, secondary_color, is_active, created_at, updated_at
	          FROM schools`
	if activeOnly {
		query += ` WHERE is_active = 1`
	}
	query += ` ORDER BY name`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var schools []domain.School
	for rows.Next() {
		var s domain.School
		var shortName, address, phone, logoURL, primaryColor, secondaryColor sql.NullString
		if err := rows.Scan(&s.ID, &s.SchoolID, &s.Name,
			&shortName, &address, &phone,
			&s.OrganizationType, &logoURL, &primaryColor, &secondaryColor, &s.IsActive, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		if shortName.Valid {
			s.ShortName = shortName.String
		}
		if address.Valid {
			s.Address = address.String
		}
		if phone.Valid {
			s.Phone = phone.String
		}
		if logoURL.Valid {
			s.LogoURL = logoURL.String
		}
		if primaryColor.Valid {
			s.PrimaryColor = primaryColor.String
		}
		if secondaryColor.Valid {
			s.SecondaryColor = secondaryColor.String
		}
		schools = append(schools, s)
	}
	return schools, nil
}

func (r *SchoolRepository) Update(school *domain.School) error {
	query := `UPDATE schools SET name = ?, short_name = ?, address = ?, phone = ?, organization_type = ?, logo_url = ?, primary_color = ?, secondary_color = ?, is_active = ?, updated_at = GETDATE()
	         WHERE id = ?`
	result, err := r.db.Exec(query, school.Name, school.ShortName, school.Address, school.Phone, school.OrganizationType, school.LogoURL, school.PrimaryColor, school.SecondaryColor, school.IsActive, school.ID)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("school not found")
	}
	return nil
}
