package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"bagkontur.local/app/internal/ai"
	"bagkontur.local/app/internal/config"
	"bagkontur.local/app/internal/domain"
	"bagkontur.local/app/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type memoryStore struct {
	user                                                                                                                                         domain.User
	users                                                                                                                                        []domain.User
	ticket                                                                                                                                       *domain.Ticket
	tickets                                                                                                                                      map[string]domain.Ticket
	events                                                                                                                                       int
	order                                                                                                                                        []string
	userLookupErr, errorCreateUser, errorCreateTicket, errorSetAI, errorUpdateTicket, errorDeleteTicket, errorTicket, errorSetStatus, errorEvent error
}

func (m *memoryStore) UserByEmail(context.Context, string, string) (domain.User, error) {
	return m.user, m.userLookupErr
}
func (m *memoryStore) UserByID(context.Context, string, string) (domain.User, error) {
	return m.user, nil
}
func (m *memoryStore) CreateUser(_ context.Context, u domain.User) error {
	m.users = append(m.users, u)
	return m.errorCreateUser
}
func (m *memoryStore) ListUsers(context.Context, string) ([]domain.User, error) { return m.users, nil }
func (m *memoryStore) CreateTicket(_ context.Context, t *domain.Ticket) error {
	m.order = append(m.order, "save")
	if m.errorCreateTicket != nil {
		return m.errorCreateTicket
	}
	copy := *t
	m.ticket = &copy
	if m.tickets == nil {
		m.tickets = map[string]domain.Ticket{}
	}
	m.tickets[t.ID] = copy
	return nil
}
func (m *memoryStore) SetAI(_ context.Context, t *domain.Ticket) error {
	m.order = append(m.order, "save-ai")
	if m.errorSetAI != nil {
		return m.errorSetAI
	}
	copy := *t
	m.ticket = &copy
	if m.tickets == nil {
		m.tickets = map[string]domain.Ticket{}
	}
	m.tickets[t.ID] = copy
	return nil
}
func (m *memoryStore) UpdateTicket(_ context.Context, t *domain.Ticket) error {
	if m.errorUpdateTicket != nil {
		return m.errorUpdateTicket
	}
	if m.tickets == nil {
		m.tickets = map[string]domain.Ticket{}
	}
	m.tickets[t.ID] = *t
	return nil
}
func (m *memoryStore) DeleteTicket(_ context.Context, _, id string) error {
	if m.errorDeleteTicket != nil {
		return m.errorDeleteTicket
	}
	delete(m.tickets, id)
	return nil
}
func (m *memoryStore) Ticket(_ context.Context, _, id string) (domain.Ticket, error) {
	if m.errorTicket != nil {
		return domain.Ticket{}, m.errorTicket
	}
	if t, ok := m.tickets[id]; ok {
		return t, nil
	}
	if m.ticket != nil && m.ticket.ID == id {
		return *m.ticket, nil
	}
	return domain.Ticket{}, repository.ErrNotFound
}
func (m *memoryStore) Tickets(context.Context, string, string, bool) ([]domain.Ticket, error) {
	if m.ticket == nil {
		return []domain.Ticket{}, nil
	}
	return []domain.Ticket{*m.ticket}, nil
}
func (m *memoryStore) SetStatus(_ context.Context, _, id, status string) error {
	if m.errorSetStatus != nil {
		return m.errorSetStatus
	}
	t := m.tickets[id]
	t.Status = status
	m.tickets[id] = t
	return nil
}
func (m *memoryStore) RecordEvent(context.Context, string, string, string, string, string, string) error {
	m.events++
	return m.errorEvent
}

type fakeAI struct {
	rec        ai.Recommendation
	err        error
	called     bool
	input      ai.Input
	beforeCall func()
}

func (f *fakeAI) Recommend(_ context.Context, in ai.Input) (ai.Recommendation, error) {
	f.called = true
	f.input = in
	if f.beforeCall != nil {
		f.beforeCall()
	}
	return f.rec, f.err
}
func newService(store *memoryStore, provider ai.Provider) *Service {
	return &Service{Store: store, Config: config.Config{JWTSecret: strings.Repeat("s", 40)}, AI: provider}
}

func TestRoleValidTable(t *testing.T) {
	cases := []struct {
		name string
		role domain.Role
		want bool
	}{{"employee", domain.RoleEmployee, true}, {"specialist", domain.RoleSpecialist, true}, {"manager", domain.RoleManager, true}, {"admin", domain.RoleAdmin, true}, {"unknown", domain.Role("owner"), false}, {"empty", domain.Role(""), false}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.role.Valid(); got != tc.want {
				t.Fatalf("Valid()=%v want %v", got, tc.want)
			}
		})
	}
}

func TestCreateUserTable(t *testing.T) {
	cases := []struct {
		name, email, fullName, password string
		role                            domain.Role
		wantErr                         bool
	}{{"empty email", "", "Test User", "long-password", domain.RoleEmployee, true}, {"malformed email", "not-mail", "Test User", "long-password", domain.RoleEmployee, true}, {"empty name", "user@example.org", " ", "long-password", domain.RoleEmployee, true}, {"short password", "user@example.org", "Test User", "short", domain.RoleEmployee, true}, {"invalid role", "user@example.org", "Test User", "long-password", domain.Role("owner"), true}, {"valid values", " USER@Example.org ", " Test User ", "long-password", domain.RoleSpecialist, false}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := &memoryStore{}
			got, err := newService(store, nil).CreateUser(context.Background(), "org-1", tc.email, tc.fullName, tc.password, tc.role)
			if (err != nil) != tc.wantErr {
				t.Fatalf("error=%v wantErr=%v", err, tc.wantErr)
			}
			if tc.wantErr {
				if len(store.users) != 0 {
					t.Fatal("invalid user reached repository")
				}
				return
			}
			if got.Email != "user@example.org" || got.FullName != "Test User" || got.Role != tc.role || got.PasswordHash != "" {
				t.Fatalf("unexpected returned user: %+v", got)
			}
			if len(store.users) != 1 {
				t.Fatalf("stored users=%d", len(store.users))
			}
			if bcrypt.CompareHashAndPassword([]byte(store.users[0].PasswordHash), []byte(tc.password)) != nil {
				t.Fatal("stored password is not a valid hash")
			}
		})
	}
}

func TestLoginTable(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("correct-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name, password string
		lookupErr      error
		wantErr        bool
	}{{"valid login", "correct-password", nil, false}, {"wrong password", "wrong-password", nil, true}, {"unknown account", "correct-password", repository.ErrNotFound, true}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := &memoryStore{user: domain.User{ID: "user-7", OrganizationID: "org-2", Email: "a@b.test", Role: domain.RoleEmployee, PasswordHash: string(hash)}, userLookupErr: tc.lookupErr}
			u, raw, err := newService(store, nil).Login(context.Background(), "acme", "a@b.test", tc.password)
			if (err != nil) != tc.wantErr {
				t.Fatalf("error=%v wantErr=%v", err, tc.wantErr)
			}
			if tc.wantErr {
				if raw != "" {
					t.Fatal("token returned on failed login")
				}
				return
			}
			if u.ID != "user-7" || raw == "" {
				t.Fatalf("user/token missing: %+v", u)
			}
			claims := &domain.Claims{}
			parsed, err := jwt.ParseWithClaims(raw, claims, func(*jwt.Token) (any, error) { return []byte(strings.Repeat("s", 40)), nil })
			if err != nil || !parsed.Valid {
				t.Fatalf("invalid JWT: %v", err)
			}
			if claims.Subject != u.ID || claims.OrganizationID != u.OrganizationID || claims.Role != u.Role || claims.ExpiresAt.Time.Before(time.Now()) {
				t.Fatalf("incorrect claims: %+v", claims)
			}
		})
	}
}

func TestCreateTicketTable(t *testing.T) {
	cases := []struct {
		name                   string
		in                     NewTicket
		aiRec                  ai.Recommendation
		aiErr, saveErr, setErr error
		wantStatus, wantReason string
		wantErr                bool
	}{{"requires title", NewTicket{Description: "problem"}, ai.Recommendation{}, nil, nil, nil, "", "", true}, {"requires description", NewTicket{Title: "problem"}, ai.Recommendation{}, nil, nil, nil, "", "", true}, {"database failure", NewTicket{Title: "x", Description: "y"}, ai.Recommendation{}, nil, errors.New("db unavailable"), nil, "", "", true}, {"provider unavailable", NewTicket{Title: " x ", Description: " y ", Steps: "one", Expected: "right", Actual: "wrong", Environment: "Windows"}, ai.Recommendation{}, errors.New("timeout"), nil, nil, "in_queue", "provider_error_or_unavailable", false}, {"unknown category", NewTicket{Title: "x", Description: "y"}, ai.Recommendation{Summary: "summary", Category: "alien", Queue: "general_queue"}, nil, nil, nil, "in_queue", "invalid_or_unknown_recommendation", false}, {"wrong queue", NewTicket{Title: "x", Description: "y"}, ai.Recommendation{Summary: "summary", Category: "network", Queue: "employee-5"}, nil, nil, nil, "in_queue", "invalid_or_unknown_recommendation", false}, {"valid recommendation", NewTicket{Title: " x ", Description: " y ", Steps: "one", Expected: "right", Actual: "wrong", Environment: "Windows"}, ai.Recommendation{Summary: "summary", Category: "network", Queue: "network_support"}, nil, nil, nil, "in_queue", "", false}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := &memoryStore{}
			provider := &fakeAI{rec: tc.aiRec, err: tc.aiErr}
			provider.beforeCall = func() {
				if store.ticket == nil {
					t.Error("AI called before ticket persisted")
				}
			}
			if tc.saveErr != nil {
				store.errorCreateTicket = tc.saveErr
			}
			if tc.setErr != nil {
				store.errorSetAI = tc.setErr
			}
			got, err := newService(store, provider).CreateTicket(context.Background(), "org-1", "user-1", tc.in)
			if (err != nil) != tc.wantErr {
				t.Fatalf("error=%v wantErr=%v", err, tc.wantErr)
			}
			if tc.wantErr {
				if tc.saveErr == nil && provider.called {
					t.Fatal("AI called after validation failure")
				}
				return
			}
			if got.Status != tc.wantStatus || got.FallbackReason != tc.wantReason {
				t.Fatalf("status/fallback=%s/%s", got.Status, got.FallbackReason)
			}
			if !provider.called {
				t.Fatal("AI provider not called")
			}
			if strings.TrimSpace(tc.in.Title) != "" && (got.Title != strings.TrimSpace(tc.in.Title) || got.Description != strings.TrimSpace(tc.in.Description) || got.Steps != tc.in.Steps || got.Expected != tc.in.Expected || got.Actual != tc.in.Actual || got.Environment != tc.in.Environment) {
				t.Fatalf("ticket fields were not preserved: %+v", got)
			}
			if tc.name == "valid recommendation" && (got.RecommendedCategory != "network" || got.RecommendedQueue != "network_support" || got.Summary != "summary") {
				t.Fatalf("recommendation missing: %+v", got)
			}
			if tc.saveErr == nil && len(store.order) != 2 {
				t.Fatalf("persistence calls=%v", store.order)
			}
			if tc.setErr != nil && !errors.Is(err, tc.setErr) {
				t.Fatalf("SetAI error not propagated: %v", err)
			}
		})
	}
}

func TestChangeStatusTable(t *testing.T) {
	cases := []struct {
		name, role, from, to string
		storeErr             error
		wantErr              bool
		wantStatus           string
		wantEvents           int
	}{{"employee forbidden", "employee", "in_queue", "in_progress", nil, true, "in_queue", 0}, {"manager read-only", "manager", "in_queue", "in_progress", nil, true, "in_queue", 0}, {"unsupported status", "specialist", "in_queue", "unknown", nil, true, "in_queue", 0}, {"invalid jump", "specialist", "new", "resolved", nil, true, "new", 0}, {"missing ticket", "specialist", "in_queue", "in_progress", repository.ErrNotFound, true, "", 0}, {"valid transition", "specialist", "in_queue", "in_progress", nil, false, "in_progress", 1}, {"closed cannot reopen directly", "admin", "closed", "in_queue", nil, true, "closed", 0}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := &memoryStore{tickets: map[string]domain.Ticket{"ticket-1": {ID: "ticket-1", OrganizationID: "org-1", ReporterID: "user-1", Status: tc.from}}}
			if tc.storeErr != nil {
				store.errorTicket = tc.storeErr
			}
			got, err := newService(store, nil).ChangeStatus(context.Background(), "org-1", "agent-1", tc.role, "ticket-1", tc.to)
			if (err != nil) != tc.wantErr {
				t.Fatalf("error=%v wantErr=%v", err, tc.wantErr)
			}
			if !tc.wantErr && got.Status != tc.wantStatus {
				t.Fatalf("status=%s want %s", got.Status, tc.wantStatus)
			}
			if store.events != tc.wantEvents {
				t.Fatalf("events=%d want %d", store.events, tc.wantEvents)
			}
		})
	}
}

func TestUpdateTicketTable(t *testing.T) {
	cases := []struct {
		name, role, reporter, status        string
		in                                  NewTicket
		aiRec                               ai.Recommendation
		aiErr, lookupErr, updateErr, setErr error
		wantErr, wantFallback               string
	}{{"owner edits all fields", "employee", "u1", "in_queue", NewTicket{Title: " New ", Description: " details ", Steps: "steps", Expected: "expected", Actual: "actual", Environment: "Linux"}, ai.Recommendation{Summary: "summary", Category: "network", Queue: "network_support"}, nil, nil, nil, nil, "", ""}, {"another employee cannot edit", "employee", "u2", "in_queue", NewTicket{Title: "x", Description: "y"}, ai.Recommendation{}, nil, nil, nil, nil, "not found", ""}, {"manager cannot edit", "manager", "u2", "in_queue", NewTicket{Title: "x", Description: "y"}, ai.Recommendation{}, nil, nil, nil, nil, "not found", ""}, {"processed ticket locked", "employee", "u1", "in_progress", NewTicket{Title: "x", Description: "y"}, ai.Recommendation{}, nil, nil, nil, nil, "current status", ""}, {"title required", "employee", "u1", "new", NewTicket{Description: "y"}, ai.Recommendation{}, nil, nil, nil, nil, "required", ""}, {"repository failure", "employee", "u1", "new", NewTicket{Title: "x", Description: "y"}, ai.Recommendation{}, nil, nil, errors.New("write failed"), nil, "write failed", ""}, {"AI failure keeps manual queue", "employee", "u1", "in_queue", NewTicket{Title: "x", Description: "y"}, ai.Recommendation{}, errors.New("offline"), nil, nil, nil, "", "provider_error_or_unavailable"}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			orig := domain.Ticket{ID: "t1", OrganizationID: "org1", ReporterID: tc.reporter, Title: "old", Description: "old desc", Status: tc.status}
			store := &memoryStore{tickets: map[string]domain.Ticket{"t1": orig}, errorTicket: tc.lookupErr, errorUpdateTicket: tc.updateErr, errorSetAI: tc.setErr}
			provider := &fakeAI{rec: tc.aiRec, err: tc.aiErr}
			got, err := newService(store, provider).UpdateTicket(context.Background(), "org1", "u1", tc.role, "t1", tc.in)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("error=%v want substring %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.Status != "in_queue" || got.FallbackReason != tc.wantFallback {
				t.Fatalf("unexpected updated ticket: %+v", got)
			}
			if tc.name == "owner edits all fields" && (got.Title != "New" || got.Description != "details" || got.Steps != "steps" || got.Expected != "expected" || got.Actual != "actual" || got.Environment != "Linux" || got.RecommendedCategory != "network") {
				t.Fatalf("fields or recommendation lost: %+v", got)
			}
		})
	}
}

func TestDeleteTicketTable(t *testing.T) {
	cases := []struct {
		name, role, reporter, status string
		lookupErr, deleteErr         error
		wantErr                      string
		deleted                      bool
	}{{"owner removes queued ticket", "employee", "u1", "in_queue", nil, nil, "", true}, {"other user cannot remove", "employee", "u2", "in_queue", nil, nil, "not found", false}, {"specialist cannot erase history", "specialist", "u2", "in_queue", nil, nil, "not found", false}, {"admin removes queued ticket", "admin", "u2", "in_queue", nil, nil, "", true}, {"processed item retained", "employee", "u1", "in_progress", nil, nil, "current status", false}, {"missing item", "employee", "u1", "in_queue", repository.ErrNotFound, nil, "not found", false}, {"storage failure", "employee", "u1", "new", nil, errors.New("storage down"), "storage down", false}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := &memoryStore{tickets: map[string]domain.Ticket{"t1": {ID: "t1", OrganizationID: "org1", ReporterID: tc.reporter, Status: tc.status}}, errorTicket: tc.lookupErr, errorDeleteTicket: tc.deleteErr}
			err := newService(store, nil).DeleteTicket(context.Background(), "org1", "u1", tc.role, "t1")
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("error=%v want %q", err, tc.wantErr)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			_, exists := store.tickets["t1"]
			if tc.deleted == exists {
				t.Fatalf("deleted=%v want %v", !exists, tc.deleted)
			}
			wantEvents := 0
			if tc.deleted {
				wantEvents = 1
			}
			if store.events != wantEvents {
				t.Fatalf("events=%d want %d", store.events, wantEvents)
			}
		})
	}
}

func TestTransitionTable(t *testing.T) {
	cases := []struct {
		from, to string
		want     bool
	}{{"new", "in_queue", true}, {"new", "in_progress", false}, {"in_queue", "in_progress", true}, {"in_queue", "closed", false}, {"in_progress", "waiting_reporter", true}, {"in_progress", "resolved", true}, {"in_progress", "in_queue", true}, {"waiting_reporter", "in_progress", true}, {"waiting_reporter", "in_queue", true}, {"waiting_reporter", "resolved", false}, {"resolved", "closed", true}, {"resolved", "in_queue", true}, {"resolved", "in_progress", false}, {"closed", "in_queue", false}, {"unknown", "new", false}}
	for _, tc := range cases {
		t.Run(tc.from+"_to_"+tc.to, func(t *testing.T) {
			if got := transition(tc.from, tc.to); got != tc.want {
				t.Fatalf("transition(%q,%q)=%v want %v", tc.from, tc.to, got, tc.want)
			}
		})
	}
}
