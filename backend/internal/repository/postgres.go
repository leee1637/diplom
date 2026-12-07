package repository

import (
	"bagkontur.local/app/internal/domain"
	"context"
	"database/sql"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"time"
)

var ErrNotFound = errors.New("not found")

type DB interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}
type Store struct{ Pool DB }

func (s *Store) Bootstrap(ctx context.Context, slug, name, email, fullName, hash string) error {
	_, err := s.Pool.Exec(ctx, `INSERT INTO organizations(id,slug,name) VALUES(gen_random_uuid(),$1,$2) ON CONFLICT(slug) DO NOTHING`, slug, name)
	if err != nil {
		return err
	}
	var org string
	if err = s.Pool.QueryRow(ctx, `SELECT id::text FROM organizations WHERE slug=$1`, slug).Scan(&org); err != nil {
		return err
	}
	_, err = s.Pool.Exec(ctx, `INSERT INTO users(id,organization_id,email,full_name,password_hash,role) VALUES(gen_random_uuid(),$1,$2,$3,$4,'admin') ON CONFLICT(organization_id,email) DO NOTHING`, org, email, fullName, hash)
	return err
}
func (s *Store) UserByEmail(ctx context.Context, slug, email string) (domain.User, error) {
	var u domain.User
	err := s.Pool.QueryRow(ctx, `SELECT u.id::text,u.organization_id::text,u.email,u.full_name,u.password_hash,u.role FROM users u JOIN organizations o ON o.id=u.organization_id WHERE o.slug=$1 AND u.email=$2 AND u.disabled_at IS NULL`, slug, email).Scan(&u.ID, &u.OrganizationID, &u.Email, &u.FullName, &u.PasswordHash, &u.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, ErrNotFound
	}
	return u, err
}
func (s *Store) UserByID(ctx context.Context, org, id string) (domain.User, error) {
	var u domain.User
	err := s.Pool.QueryRow(ctx, `SELECT id::text,organization_id::text,email,full_name,role FROM users WHERE id=$1 AND organization_id=$2 AND disabled_at IS NULL`, id, org).Scan(&u.ID, &u.OrganizationID, &u.Email, &u.FullName, &u.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, ErrNotFound
	}
	return u, err
}
func (s *Store) CreateUser(ctx context.Context, u domain.User) error {
	_, err := s.Pool.Exec(ctx, `INSERT INTO users(id,organization_id,email,full_name,password_hash,role) VALUES($1,$2,$3,$4,$5,$6)`, u.ID, u.OrganizationID, u.Email, u.FullName, u.PasswordHash, u.Role)
	return err
}
func (s *Store) ListUsers(ctx context.Context, org string) ([]domain.User, error) {
	rows, err := s.Pool.Query(ctx, `SELECT id::text,organization_id::text,email,full_name,role FROM users WHERE organization_id=$1 AND disabled_at IS NULL ORDER BY full_name`, org)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.User{}
	for rows.Next() {
		var u domain.User
		if err = rows.Scan(&u.ID, &u.OrganizationID, &u.Email, &u.FullName, &u.Role); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}
func (s *Store) CreateTicket(ctx context.Context, t *domain.Ticket) error {
	now := time.Now().UTC()
	t.CreatedAt = now
	t.UpdatedAt = now
	_, err := s.Pool.Exec(ctx, `INSERT INTO tickets(id,organization_id,reporter_id,title,description,steps,expected_result,actual_result,environment,category,status,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,NULLIF($10,''),'new',$11,$11)`, t.ID, t.OrganizationID, t.ReporterID, t.Title, t.Description, t.Steps, t.Expected, t.Actual, t.Environment, t.Category, now)
	return err
}
func (s *Store) SetAI(ctx context.Context, t *domain.Ticket) error {
	t.UpdatedAt = time.Now().UTC()
	_, err := s.Pool.Exec(ctx, `UPDATE tickets SET ai_summary=NULLIF($2,''),recommended_category=NULLIF($3,''),recommended_queue=NULLIF($4,''),fallback_reason=NULLIF($5,''),status='in_queue',updated_at=$6 WHERE id=$1 AND organization_id=$7`, t.ID, t.Summary, t.RecommendedCategory, t.RecommendedQueue, t.FallbackReason, t.UpdatedAt, t.OrganizationID)
	return err
}
func (s *Store) UpdateTicket(ctx context.Context, t *domain.Ticket) error {
	t.UpdatedAt = time.Now().UTC()
	_, err := s.Pool.Exec(ctx, `UPDATE tickets SET title=$3,description=$4,steps=$5,expected_result=$6,actual_result=$7,environment=$8,updated_at=$9 WHERE id=$1 AND organization_id=$2 AND deleted_at IS NULL`, t.ID, t.OrganizationID, t.Title, t.Description, t.Steps, t.Expected, t.Actual, t.Environment, t.UpdatedAt)
	return err
}
func (s *Store) DeleteTicket(ctx context.Context, org, id string) error {
	tag, err := s.Pool.Exec(ctx, `UPDATE tickets SET deleted_at=now(),updated_at=now() WHERE id=$1 AND organization_id=$2 AND deleted_at IS NULL`, id, org)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
func (s *Store) Ticket(ctx context.Context, org, id string) (domain.Ticket, error) {
	var t domain.Ticket
	err := s.Pool.QueryRow(ctx, `SELECT id::text,organization_id::text,reporter_id::text,title,description,steps,expected_result,actual_result,environment,COALESCE(category,''),COALESCE(recommended_category,''),COALESCE(recommended_queue,''),COALESCE(ai_summary,''),COALESCE(fallback_reason,''),status,created_at,updated_at FROM tickets WHERE id=$1 AND organization_id=$2 AND deleted_at IS NULL`, id, org).Scan(&t.ID, &t.OrganizationID, &t.ReporterID, &t.Title, &t.Description, &t.Steps, &t.Expected, &t.Actual, &t.Environment, &t.Category, &t.RecommendedCategory, &t.RecommendedQueue, &t.Summary, &t.FallbackReason, &t.Status, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return t, ErrNotFound
	}
	return t, err
}
func (s *Store) Tickets(ctx context.Context, org, reporter string, onlyMine bool) ([]domain.Ticket, error) {
	q := `SELECT id::text,organization_id::text,reporter_id::text,title,description,steps,expected_result,actual_result,environment,COALESCE(category,''),COALESCE(recommended_category,''),COALESCE(recommended_queue,''),COALESCE(ai_summary,''),COALESCE(fallback_reason,''),status,created_at,updated_at FROM tickets WHERE organization_id=$1 AND deleted_at IS NULL`
	args := []any{org}
	if onlyMine {
		q += ` AND reporter_id=$2`
		args = append(args, reporter)
	}
	q += ` ORDER BY created_at DESC LIMIT 200`
	rows, err := s.Pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Ticket{}
	for rows.Next() {
		var t domain.Ticket
		if err = rows.Scan(&t.ID, &t.OrganizationID, &t.ReporterID, &t.Title, &t.Description, &t.Steps, &t.Expected, &t.Actual, &t.Environment, &t.Category, &t.RecommendedCategory, &t.RecommendedQueue, &t.Summary, &t.FallbackReason, &t.Status, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
func (s *Store) SetStatus(ctx context.Context, org, id, status string) error {
	tag, err := s.Pool.Exec(ctx, `UPDATE tickets SET status=$3,updated_at=now() WHERE id=$1 AND organization_id=$2 AND deleted_at IS NULL`, id, org, status)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
func (s *Store) RecordEvent(ctx context.Context, org, ticket, actor, kind, oldv, newv string) error {
	_, err := s.Pool.Exec(ctx, `INSERT INTO ticket_events(id,organization_id,ticket_id,actor_id,event_type,old_value,new_value) VALUES(gen_random_uuid(),$1,$2,$3,$4,NULLIF($5,''),NULLIF($6,''))`, org, ticket, actor, kind, oldv, newv)
	return err
}

var _ = sql.ErrNoRows
