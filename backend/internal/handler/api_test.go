package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"bagkontur.local/app/internal/ai"
	"bagkontur.local/app/internal/config"
	"bagkontur.local/app/internal/domain"
	"bagkontur.local/app/internal/repository"
	"bagkontur.local/app/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type apiStore struct {
	user    domain.User
	tickets map[string]domain.Ticket
	users   []domain.User
}

func (s *apiStore) UserByEmail(context.Context, string, string) (domain.User, error) {
	return s.user, nil
}
func (s *apiStore) UserByID(_ context.Context, org, id string) (domain.User, error) {
	if s.user.ID == id && s.user.OrganizationID == org {
		return s.user, nil
	}
	return domain.User{}, repository.ErrNotFound
}
func (s *apiStore) CreateUser(_ context.Context, u domain.User) error {
	s.users = append(s.users, u)
	return nil
}
func (s *apiStore) ListUsers(context.Context, string) ([]domain.User, error) { return s.users, nil }
func (s *apiStore) CreateTicket(_ context.Context, t *domain.Ticket) error {
	if s.tickets == nil {
		s.tickets = map[string]domain.Ticket{}
	}
	s.tickets[t.ID] = *t
	return nil
}
func (s *apiStore) SetAI(_ context.Context, t *domain.Ticket) error {
	t.Status = "in_queue"
	s.tickets[t.ID] = *t
	return nil
}
func (s *apiStore) UpdateTicket(_ context.Context, t *domain.Ticket) error {
	s.tickets[t.ID] = *t
	return nil
}
func (s *apiStore) DeleteTicket(_ context.Context, org, id string) error {
	t, ok := s.tickets[id]
	if !ok || t.OrganizationID != org {
		return repository.ErrNotFound
	}
	delete(s.tickets, id)
	return nil
}
func (s *apiStore) Ticket(_ context.Context, org, id string) (domain.Ticket, error) {
	t, ok := s.tickets[id]
	if !ok || t.OrganizationID != org {
		return domain.Ticket{}, repository.ErrNotFound
	}
	return t, nil
}
func (s *apiStore) Tickets(_ context.Context, org, user string, mine bool) ([]domain.Ticket, error) {
	out := []domain.Ticket{}
	for _, t := range s.tickets {
		if t.OrganizationID == org && (!mine || t.ReporterID == user) {
			out = append(out, t)
		}
	}
	return out, nil
}
func (s *apiStore) SetStatus(_ context.Context, org, id, status string) error {
	t, err := s.Ticket(context.Background(), org, id)
	if err != nil {
		return err
	}
	t.Status = status
	s.tickets[id] = t
	return nil
}
func (s *apiStore) RecordEvent(context.Context, string, string, string, string, string, string) error {
	return nil
}

func setupAPI(role domain.Role) (*gin.Engine, *apiStore, string) {
	gin.SetMode(gin.TestMode)
	hash, _ := bcrypt.GenerateFromPassword([]byte("correct-password"), bcrypt.MinCost)
	store := &apiStore{user: domain.User{ID: "user-1", OrganizationID: "org-1", Email: "user@example.test", FullName: "Test User", Role: role, PasswordHash: string(hash)}, tickets: map[string]domain.Ticket{}}
	secret := strings.Repeat("z", 40)
	svc := &service.Service{Store: store, Config: config.Config{JWTSecret: secret}, AI: ai.Disabled{}}
	router := (&API{S: svc, JWTSecret: secret}).Router()
	claims := domain.Claims{OrganizationID: "org-1", Role: role, RegisteredClaims: jwt.RegisteredClaims{Subject: "user-1", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}}
	tok, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	return router, store, tok
}
func perform(r http.Handler, method, path, body, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestHealthAndAuthenticationTable(t *testing.T) {
	router, _, token := setupAPI(domain.RoleEmployee)
	cases := []struct {
		name, method, path, token string
		want                      int
	}{{"health", "GET", "/healthz", "", 200}, {"protected without token", "GET", "/api/v1/tickets", "", 401}, {"protected with bad token", "GET", "/api/v1/tickets", "broken", 401}, {"protected with valid token", "GET", "/api/v1/tickets", token, 200}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := perform(router, tc.method, tc.path, "", tc.token)
			if w.Code != tc.want {
				t.Fatalf("status=%d body=%s want=%d", w.Code, w.Body.String(), tc.want)
			}
		})
	}
}

func TestLoginTable(t *testing.T) {
	router, _, _ := setupAPI(domain.RoleEmployee)
	cases := []struct {
		name, body string
		want       int
	}{{"success", `{"organizationSlug":"demo","email":"user@example.test","password":"correct-password"}`, 200}, {"wrong password", `{"organizationSlug":"demo","email":"user@example.test","password":"bad-password"}`, 401}, {"invalid email", `{"organizationSlug":"demo","email":"bad","password":"x"}`, 400}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := perform(router, "POST", "/api/v1/auth/login", tc.body, "")
			if w.Code != tc.want {
				t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
			}
		})
	}
}

func TestTicketCRUDHTTPTable(t *testing.T) {
	router, store, token := setupAPI(domain.RoleEmployee)
	createBody := `{"title":"VPN disconnects","description":"Client drops after login","steps":"1. Connect","expectedResult":"VPN stays connected","actualResult":"Disconnects","environment":"Windows 11"}`
	created := perform(router, "POST", "/api/v1/tickets", createBody, token)
	if created.Code != 201 {
		t.Fatalf("create status=%d body=%s", created.Code, created.Body.String())
	}
	var item domain.Ticket
	if err := json.Unmarshal(created.Body.Bytes(), &item); err != nil {
		t.Fatal(err)
	}
	if item.Status != "in_queue" || item.Title != "VPN disconnects" || item.Expected != "VPN stays connected" || item.Environment != "Windows 11" {
		t.Fatalf("ticket fields missing from response: %+v", item)
	}
	get := perform(router, "GET", "/api/v1/tickets/"+item.ID, "", token)
	if get.Code != 200 {
		t.Fatalf("get status=%d body=%s", get.Code, get.Body.String())
	}
	update := perform(router, "PATCH", "/api/v1/tickets/"+item.ID, `{"title":"VPN disconnects again","description":"Updated report","steps":"Open settings","expectedResult":"Connected","actualResult":"Dropped","environment":"Windows 11 24H2"}`, token)
	if update.Code != 200 {
		t.Fatalf("update status=%d body=%s", update.Code, update.Body.String())
	}
	if !strings.Contains(update.Body.String(), "Updated report") || !strings.Contains(update.Body.String(), "Windows 11 24H2") {
		t.Fatalf("updated fields missing: %s", update.Body.String())
	}
	deleted := perform(router, "DELETE", "/api/v1/tickets/"+item.ID, "", token)
	if deleted.Code != 204 {
		t.Fatalf("delete status=%d body=%s", deleted.Code, deleted.Body.String())
	}
	if len(store.tickets) != 0 {
		t.Fatal("ticket remains in active list after delete")
	}
}

func TestRouteAuthorizationAndValidationTable(t *testing.T) {
	cases := []struct {
		name, role, method, path, body string
		want                           int
	}{{"empty ticket rejected", "employee", "POST", "/api/v1/tickets", `{"title":"  ","description":"details"}`, 400}, {"employee cannot change status", "employee", "PATCH", "/api/v1/tickets/missing/status", `{"status":"closed"}`, 403}, {"employee cannot list users", "employee", "GET", "/api/v1/users", "", 403}, {"admin can list users", "admin", "GET", "/api/v1/users", "", 200}, {"admin creates user", "admin", "POST", "/api/v1/users", `{"email":"new@example.test","fullName":"New User","password":"temporary-password","role":"specialist"}`, 201}, {"employee cannot add user", "employee", "POST", "/api/v1/users", `{"email":"new@example.test","fullName":"New User","password":"temporary-password","role":"specialist"}`, 403}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			router, _, token := setupAPI(domain.Role(tc.role))
			w := perform(router, tc.method, tc.path, tc.body, token)
			if w.Code != tc.want {
				t.Fatalf("status=%d body=%s want=%d", w.Code, w.Body.String(), tc.want)
			}
		})
	}
}
