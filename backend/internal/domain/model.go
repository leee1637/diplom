package domain

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Role string

const (
	RoleEmployee   Role = "employee"
	RoleSpecialist Role = "specialist"
	RoleManager    Role = "manager"
	RoleAdmin      Role = "admin"
)

func (r Role) Valid() bool {
	return r == RoleEmployee || r == RoleSpecialist || r == RoleManager || r == RoleAdmin
}

type User struct {
	ID             string `json:"id"`
	OrganizationID string `json:"organizationId"`
	Email          string `json:"email"`
	FullName       string `json:"fullName"`
	Role           Role   `json:"role"`
	PasswordHash   string `json:"-"`
}
type Ticket struct {
	ID                  string    `json:"id"`
	OrganizationID      string    `json:"organizationId"`
	ReporterID          string    `json:"reporterId"`
	Title               string    `json:"title"`
	Description         string    `json:"description"`
	Steps               string    `json:"steps"`
	Expected            string    `json:"expectedResult"`
	Actual              string    `json:"actualResult"`
	Environment         string    `json:"environment"`
	Category            string    `json:"category,omitempty"`
	RecommendedCategory string    `json:"recommendedCategory,omitempty"`
	RecommendedQueue    string    `json:"recommendedQueue,omitempty"`
	Summary             string    `json:"aiSummary,omitempty"`
	FallbackReason      string    `json:"fallbackReason,omitempty"`
	Status              string    `json:"status"`
	CreatedAt           time.Time `json:"createdAt"`
	UpdatedAt           time.Time `json:"updatedAt"`
}

type Claims struct {
	OrganizationID string `json:"org"`
	Role           Role   `json:"role"`
	jwt.RegisteredClaims
}
