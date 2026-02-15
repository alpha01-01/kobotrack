package domain

import "time"

type School struct {
	ID               int       `json:"id"`
	SchoolID         string    `json:"school_id"`
	Name             string    `json:"name"`
	ShortName        string    `json:"short_name,omitempty"`
	Address          string    `json:"address,omitempty"`
	Phone            string    `json:"phone,omitempty"`
	OrganizationType string    `json:"organization_type"` // "school" | "business"
	LogoURL          string    `json:"logo_url,omitempty"`
	PrimaryColor     string    `json:"primary_color,omitempty"`
	SecondaryColor   string    `json:"secondary_color,omitempty"`
	IsActive         bool      `json:"is_active"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}
