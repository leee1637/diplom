package repository

import (
	"context"
	"testing"
	"time"

	"bagkontur.local/app/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v4"
)

func setupStore(t *testing.T) (*Store, pgxmock.PgxPoolIface) {
	t.Helper()
	pool, err := pgxmock.NewPool()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return &Store{Pool: pool}, pool
}
func verify(t *testing.T, p pgxmock.PgxPoolIface) {
	t.Helper()
	if err := p.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

var userCols = []string{"id", "organization_id", "email", "full_name", "role"}
var ticketCols = []string{"id", "organization_id", "reporter_id", "title", "description", "steps", "expected_result", "actual_result", "environment", "category", "recommended_category", "recommended_queue", "ai_summary", "fallback_reason", "status", "created_at", "updated_at"}

func ticketRow() []any {
	return []any{"t1", "org1", "u1", "VPN", "Connection issue", "open app", "connected", "timeout", "Win", "", "network", "network_support", "summary", "", "in_queue", time.Now(), time.Now()}
}

func TestBootstrapTable(t *testing.T) {
	store, m := setupStore(t)
	m.ExpectExec("INSERT INTO organizations").WithArgs("acme", "Acme Ltd").WillReturnResult(pgxmock.NewResult("INSERT", 1))
	m.ExpectQuery("SELECT id::text FROM organizations").WithArgs("acme").WillReturnRows(pgxmock.NewRows([]string{"id"}).AddRow("org-1"))
	m.ExpectExec("INSERT INTO users").WithArgs("org-1", "admin@acme.test", "Admin", "hash").WillReturnResult(pgxmock.NewResult("INSERT", 1))
	if err := store.Bootstrap(context.Background(), "acme", "Acme Ltd", "admin@acme.test", "Admin", "hash"); err != nil {
		t.Fatal(err)
	}
	verify(t, m)
}

func TestUserLookupsTable(t *testing.T) {
	cases := []struct {
		name, sql    string
		args         []any
		columns      []string
		values       []any
		call         func(*Store) (domain.User, error)
		wantNotFound bool
	}{{"lookup by organization slug", "SELECT u.id::text", []any{"acme", "a@b.test"}, []string{"id", "organization_id", "email", "full_name", "password_hash", "role"}, []any{"u1", "org1", "a@b.test", "A User", "hash", "employee"}, func(s *Store) (domain.User, error) { return s.UserByEmail(context.Background(), "acme", "a@b.test") }, false}, {"lookup by id and tenant", "SELECT id::text,organization_id::text", []any{"u1", "org1"}, userCols, []any{"u1", "org1", "a@b.test", "A User", "employee"}, func(s *Store) (domain.User, error) { return s.UserByID(context.Background(), "org1", "u1") }, false}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store, m := setupStore(t)
			m.ExpectQuery(tc.sql).WithArgs(tc.args...).WillReturnRows(pgxmock.NewRows(tc.columns).AddRow(tc.values...))
			got, err := tc.call(store)
			if err != nil {
				t.Fatal(err)
			}
			if got.ID != "u1" || got.OrganizationID != "org1" || got.Email != "a@b.test" {
				t.Fatalf("unexpected user %+v", got)
			}
			verify(t, m)
		})
	}
	t.Run("missing account maps to sentinel", func(t *testing.T) {
		store, m := setupStore(t)
		m.ExpectQuery("SELECT id::text,organization_id::text").WithArgs("missing", "org1").WillReturnError(pgx.ErrNoRows)
		_, err := store.UserByID(context.Background(), "org1", "missing")
		if err != ErrNotFound {
			t.Fatalf("error=%v", err)
		}
		verify(t, m)
	})
}
func TestCreateUserAndListUsersTable(t *testing.T) {
	t.Run("create user", func(t *testing.T) {
		store, m := setupStore(t)
		u := domain.User{ID: "u1", OrganizationID: "org1", Email: "a@b.test", FullName: "A User", PasswordHash: "hash", Role: domain.RoleAdmin}
		m.ExpectExec("INSERT INTO users").WithArgs(u.ID, u.OrganizationID, u.Email, u.FullName, u.PasswordHash, u.Role).WillReturnResult(pgxmock.NewResult("INSERT", 1))
		if err := store.CreateUser(context.Background(), u); err != nil {
			t.Fatal(err)
		}
		verify(t, m)
	})
	t.Run("list users", func(t *testing.T) {
		store, m := setupStore(t)
		m.ExpectQuery("SELECT id::text,organization_id::text,email,full_name,role FROM users").WithArgs("org1").WillReturnRows(pgxmock.NewRows(userCols).AddRow("u1", "org1", "a@b.test", "A User", "admin").AddRow("u2", "org1", "b@b.test", "B User", "employee"))
		got, err := store.ListUsers(context.Background(), "org1")
		if err != nil || len(got) != 2 {
			t.Fatalf("users=%v error=%v", got, err)
		}
		verify(t, m)
	})
}
func TestTicketCreateAndUpdateTable(t *testing.T) {
	ctx := context.Background()
	t.Run("create persists every report field", func(t *testing.T) {
		store, m := setupStore(t)
		item := domain.Ticket{ID: "t1", OrganizationID: "org1", ReporterID: "u1", Title: "VPN", Description: "Issue", Steps: "steps", Expected: "works", Actual: "fails", Environment: "Windows"}
		m.ExpectExec("INSERT INTO tickets").WithArgs("t1", "org1", "u1", "VPN", "Issue", "steps", "works", "fails", "Windows", "", pgxmock.AnyArg()).WillReturnResult(pgxmock.NewResult("INSERT", 1))
		if err := store.CreateTicket(ctx, &item); err != nil {
			t.Fatal(err)
		}
		if item.CreatedAt.IsZero() || item.UpdatedAt.IsZero() {
			t.Fatal("timestamps were not set")
		}
		verify(t, m)
	})
	t.Run("update fields remains tenant scoped", func(t *testing.T) {
		store, m := setupStore(t)
		item := domain.Ticket{ID: "t1", OrganizationID: "org1", Title: "Changed", Description: "New"}
		m.ExpectExec("UPDATE tickets SET title=").WithArgs("t1", "org1", "Changed", "New", "", "", "", "", pgxmock.AnyArg()).WillReturnResult(pgxmock.NewResult("UPDATE", 1))
		if err := store.UpdateTicket(ctx, &item); err != nil {
			t.Fatal(err)
		}
		verify(t, m)
	})
}
func TestSetAITable(t *testing.T) {
	store, m := setupStore(t)
	item := domain.Ticket{ID: "t1", OrganizationID: "org1", Summary: "AI summary", RecommendedCategory: "network", RecommendedQueue: "network_support"}
	m.ExpectExec("UPDATE tickets SET ai_summary=").WithArgs("t1", "AI summary", "network", "network_support", "", pgxmock.AnyArg(), "org1").WillReturnResult(pgxmock.NewResult("UPDATE", 1))
	if err := store.SetAI(context.Background(), &item); err != nil {
		t.Fatal(err)
	}
	verify(t, m)
}
func TestTicketLookupAndListTable(t *testing.T) {
	ctx := context.Background()
	t.Run("get single scoped ticket", func(t *testing.T) {
		store, m := setupStore(t)
		m.ExpectQuery("SELECT id::text,organization_id::text,reporter_id::text").WithArgs("t1", "org1").WillReturnRows(pgxmock.NewRows(ticketCols).AddRow(ticketRow()...))
		got, err := store.Ticket(ctx, "org1", "t1")
		if err != nil || got.Title != "VPN" || got.Expected != "connected" || got.RecommendedQueue != "network_support" {
			t.Fatalf("ticket=%+v error=%v", got, err)
		}
		verify(t, m)
	})
	cases := []struct {
		name string
		mine bool
		args []any
	}{{"organization queue", false, []any{"org1"}}, {"reporter queue", true, []any{"org1", "u1"}}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store, m := setupStore(t)
			m.ExpectQuery("SELECT id::text,organization_id::text,reporter_id::text").WithArgs(tc.args...).WillReturnRows(pgxmock.NewRows(ticketCols).AddRow(ticketRow()...))
			got, err := store.Tickets(ctx, "org1", "u1", tc.mine)
			if err != nil || len(got) != 1 {
				t.Fatalf("tickets=%v error=%v", got, err)
			}
			verify(t, m)
		})
	}
}
func TestDeleteStatusAndAuditTable(t *testing.T) {
	ctx := context.Background()
	t.Run("soft delete", func(t *testing.T) {
		store, m := setupStore(t)
		m.ExpectExec("UPDATE tickets SET deleted_at=").WithArgs("t1", "org1").WillReturnResult(pgxmock.NewResult("UPDATE", 1))
		if err := store.DeleteTicket(ctx, "org1", "t1"); err != nil {
			t.Fatal(err)
		}
		verify(t, m)
	})
	t.Run("missing delete", func(t *testing.T) {
		store, m := setupStore(t)
		m.ExpectExec("UPDATE tickets SET deleted_at=").WithArgs("t1", "org1").WillReturnResult(pgxmock.NewResult("UPDATE", 0))
		if err := store.DeleteTicket(ctx, "org1", "t1"); err != ErrNotFound {
			t.Fatalf("error=%v", err)
		}
		verify(t, m)
	})
	t.Run("status change", func(t *testing.T) {
		store, m := setupStore(t)
		m.ExpectExec("UPDATE tickets SET status=").WithArgs("t1", "org1", "in_progress").WillReturnResult(pgxmock.NewResult("UPDATE", 1))
		if err := store.SetStatus(ctx, "org1", "t1", "in_progress"); err != nil {
			t.Fatal(err)
		}
		verify(t, m)
	})
	t.Run("audit event", func(t *testing.T) {
		store, m := setupStore(t)
		m.ExpectExec("INSERT INTO ticket_events").WithArgs("org1", "t1", "u1", "status_changed", "in_queue", "in_progress").WillReturnResult(pgxmock.NewResult("INSERT", 1))
		if err := store.RecordEvent(ctx, "org1", "t1", "u1", "status_changed", "in_queue", "in_progress"); err != nil {
			t.Fatal(err)
		}
		verify(t, m)
	})
}
