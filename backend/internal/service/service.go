package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"bagkontur.local/app/internal/ai"
	"bagkontur.local/app/internal/config"
	"bagkontur.local/app/internal/domain"
	"bagkontur.local/app/internal/id"
	"bagkontur.local/app/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var ErrForbidden = errors.New("forbidden")

type Store interface {
	UserByEmail(context.Context, string, string) (domain.User, error)
	UserByID(context.Context, string, string) (domain.User, error)
	CreateUser(context.Context, domain.User) error
	ListUsers(context.Context, string) ([]domain.User, error)
	CreateTicket(context.Context, *domain.Ticket) error
	SetAI(context.Context, *domain.Ticket) error
	UpdateTicket(context.Context, *domain.Ticket) error
	DeleteTicket(context.Context, string, string) error
	Ticket(context.Context, string, string) (domain.Ticket, error)
	Tickets(context.Context, string, string, bool) ([]domain.Ticket, error)
	SetStatus(context.Context, string, string, string) error
	RecordEvent(context.Context, string, string, string, string, string, string) error
}
type Service struct {
	Store  Store
	Config config.Config
	AI     ai.Provider
}

func (s *Service) Login(ctx context.Context, slug, email, password string) (domain.User, string, error) {
	u, err := s.Store.UserByEmail(ctx, slug, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		return u, "", errors.New("invalid organization, email or password")
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) != nil {
		return u, "", errors.New("invalid organization, email or password")
	}
	claims := domain.Claims{OrganizationID: u.OrganizationID, Role: u.Role, RegisteredClaims: jwt.RegisteredClaims{Subject: u.ID, ExpiresAt: jwt.NewNumericDate(time.Now().Add(12 * time.Hour)), IssuedAt: jwt.NewNumericDate(time.Now())}}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(s.Config.JWTSecret))
	return u, signed, err
}
func (s *Service) CreateUser(ctx context.Context, org, email, name, password string, role domain.Role) (domain.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	name = strings.TrimSpace(name)
	if !strings.Contains(email, "@") || name == "" || len(password) < 10 || !role.Valid() {
		return domain.User{}, errors.New("email, full name, a password of at least 10 characters, and a valid role are required")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return domain.User{}, err
	}
	u := domain.User{ID: id.New(), OrganizationID: org, Email: email, FullName: name, Role: role, PasswordHash: string(hash)}
	err = s.Store.CreateUser(ctx, u)
	u.PasswordHash = ""
	if err != nil {
		return u, fmt.Errorf("create user: %w", err)
	}
	return u, nil
}

type NewTicket struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description" binding:"required"`
	Steps       string `json:"steps"`
	Expected    string `json:"expectedResult"`
	Actual      string `json:"actualResult"`
	Environment string `json:"environment"`
}

var queueByCategory = map[string]string{"equipment": "system_administration", "network": "network_support", "accounts": "identity_access", "software": "application_support", "internal_web": "application_support", "collaboration": "collaboration_support", "other": "general_queue"}

func (s *Service) CreateTicket(ctx context.Context, org, user string, in NewTicket) (domain.Ticket, error) {
	if strings.TrimSpace(in.Title) == "" || strings.TrimSpace(in.Description) == "" {
		return domain.Ticket{}, errors.New("title and description are required")
	}
	t := domain.Ticket{ID: id.New(), OrganizationID: org,
		ReporterID:  user,
		Title:       strings.TrimSpace(in.Title),
		Description: strings.TrimSpace(in.Description),
		Steps:       in.Steps,
		Expected:    in.Expected,
		Actual:      in.Actual,
		Environment: in.Environment,
		Status:      "new"}
	if err := s.Store.CreateTicket(ctx, &t); err != nil {
		return t, err
	}
	rec, err := s.AI.Recommend(ctx, ai.Input{Title: t.Title,
		Description: t.Description,
		Steps:       t.Steps,
		Expected:    t.Expected,
		Actual:      t.Actual,
		Environment: t.Environment})

	if err != nil {
		t.FallbackReason = "provider_error_or_unavailable"
	} else if queueByCategory[rec.Category] == "" || rec.Queue != queueByCategory[rec.Category] || rec.Summary == "" {
		t.FallbackReason = "invalid_or_unknown_recommendation"
	} else {
		t.Summary = rec.Summary
		t.RecommendedCategory = rec.Category
		t.RecommendedQueue = rec.Queue
	}
	t.Status = "in_queue"
	if err = s.Store.SetAI(ctx, &t); err != nil {
		return t, err
	}
	return t, nil
}
func (s *Service) UpdateTicket(ctx context.Context, org, actor, role, ticketID string, in NewTicket) (domain.Ticket, error) {
	current, err := s.Store.Ticket(ctx, org, ticketID)
	if err != nil {
		return current, err
	}
	staff := role == string(domain.RoleAdmin) || role == string(domain.RoleSpecialist)
	if !staff && current.ReporterID != actor {
		return current, repository.ErrNotFound
	}
	if current.Status != "new" && current.Status != "in_queue" {
		return current, errors.New("ticket can no longer be edited in its current status")
	}
	if strings.TrimSpace(in.Title) == "" || strings.TrimSpace(in.Description) == "" {
		return current, errors.New("title and description are required")
	}
	current.Title = strings.TrimSpace(in.Title)
	current.Description = strings.TrimSpace(in.Description)
	current.Steps = in.Steps
	current.Expected = in.Expected
	current.Actual = in.Actual
	current.Environment = in.Environment
	if err = s.Store.UpdateTicket(ctx, &current); err != nil {
		return current, err
	}
	current.Summary = ""
	current.RecommendedCategory = ""
	current.RecommendedQueue = ""
	current.FallbackReason = ""
	rec, aiErr := s.AI.Recommend(ctx, ai.Input{Title: current.Title, Description: current.Description, Steps: current.Steps, Expected: current.Expected, Actual: current.Actual, Environment: current.Environment})
	if aiErr != nil {
		current.FallbackReason = "provider_error_or_unavailable"
	} else if queueByCategory[rec.Category] == "" || rec.Queue != queueByCategory[rec.Category] || strings.TrimSpace(rec.Summary) == "" {
		current.FallbackReason = "invalid_or_unknown_recommendation"
	} else {
		current.Summary = strings.TrimSpace(rec.Summary)
		current.RecommendedCategory = rec.Category
		current.RecommendedQueue = rec.Queue
	}
	current.Status = "in_queue"
	if err = s.Store.SetAI(ctx, &current); err != nil {
		return current, err
	}
	_ = s.Store.RecordEvent(ctx, org, ticketID, actor, "ticket_updated", "", "updated")
	return current, nil
}
func (s *Service) DeleteTicket(ctx context.Context, org, actor, role, ticketID string) error {
	current, err := s.Store.Ticket(ctx, org, ticketID)
	if err != nil {
		return err
	}
	staff := role == string(domain.RoleAdmin)
	if !staff && current.ReporterID != actor {
		return repository.ErrNotFound
	}
	if current.Status != "new" && current.Status != "in_queue" {
		return errors.New("ticket can no longer be deleted in its current status")
	}
	if err = s.Store.DeleteTicket(ctx, org, ticketID); err != nil {
		return err
	}
	_ = s.Store.RecordEvent(ctx, org, ticketID, actor, "ticket_deleted", current.Status, "deleted")
	return nil
}

func (s *Service) ChangeStatus(ctx context.Context, org, actor, role, ticketID, status string) (domain.Ticket, error) {
	allowed := map[string]bool{"in_queue": true, "in_progress": true, "waiting_reporter": true, "resolved": true, "closed": true}
	if !allowed[status] {
		return domain.Ticket{}, errors.New("unsupported status")
	}
	if role != "admin" && role != "specialist" {
		return domain.Ticket{}, ErrForbidden
	}
	t, err := s.Store.Ticket(ctx, org, ticketID)
	if err != nil {
		return t, err
	}
	prev := t.Status
	if !transition(prev, status) {
		return t, fmt.Errorf("status transition %s → %s is not allowed", prev, status)
	}
	if err = s.Store.SetStatus(ctx, org, ticketID, status); err != nil {
		return t, err
	}
	_ = s.Store.RecordEvent(ctx, org, ticketID, actor, "status_changed", prev, status)
	return s.Store.Ticket(ctx, org, ticketID)
}
func transition(from, to string) bool {
	switch from {
	case "new":
		return to == "in_queue"
	case "in_queue":
		return to == "in_progress"
	case "in_progress":
		return to == "waiting_reporter" || to == "resolved" || to == "in_queue"
	case "waiting_reporter":
		return to == "in_progress" || to == "in_queue"
	case "resolved":
		return to == "closed" || to == "in_queue"
	}
	return false
}
