package models

import "time"

type Application struct {
	ID             int64      `json:"id"`
	OrganizationID int64      `json:"organization_id"`
	Name           string     `json:"name"`
	Description    string     `json:"description"`
	WebsiteURL     string     `json:"website_url"`
	PrivacyURL     string     `json:"privacy_url"`
	ContactEmail   string     `json:"contact_email"`
	ClientType     string     `json:"client_type"`
	Status         string     `json:"status"`
	RauthyClientID *string    `json:"rauthy_client_id"`
	ReviewerID     *int64     `json:"reviewer_id"`
	ReviewedAt     *time.Time `json:"reviewed_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type ApplicationRedirectURI struct {
	ID            int64     `json:"id"`
	ApplicationID int64     `json:"application_id"`
	URI           string    `json:"uri"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type ApplicationScopeRequest struct {
	ID            int64      `json:"id"`
	ApplicationID int64      `json:"application_id"`
	Scope         string     `json:"scope"`
	Status        string     `json:"status"`
	ReviewerID    *int64     `json:"reviewer_id"`
	ReviewedAt    *time.Time `json:"reviewed_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}
