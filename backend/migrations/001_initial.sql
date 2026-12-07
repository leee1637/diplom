-- +goose Up
CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE TABLE organizations (id UUID PRIMARY KEY DEFAULT gen_random_uuid(), slug TEXT NOT NULL UNIQUE, name TEXT NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE TABLE users (id UUID PRIMARY KEY DEFAULT gen_random_uuid(), organization_id UUID NOT NULL REFERENCES organizations(id), email TEXT NOT NULL, full_name TEXT NOT NULL, password_hash TEXT NOT NULL, role TEXT NOT NULL CHECK(role IN ('employee','specialist','manager','admin')), disabled_at TIMESTAMPTZ, created_at TIMESTAMPTZ NOT NULL DEFAULT now(), UNIQUE(organization_id,email));
CREATE INDEX users_org_role_idx ON users(organization_id,role);
CREATE TABLE tickets (id UUID PRIMARY KEY DEFAULT gen_random_uuid(), organization_id UUID NOT NULL REFERENCES organizations(id), reporter_id UUID NOT NULL REFERENCES users(id), assignee_id UUID REFERENCES users(id), title TEXT NOT NULL, description TEXT NOT NULL, steps TEXT NOT NULL DEFAULT '', expected_result TEXT NOT NULL DEFAULT '', actual_result TEXT NOT NULL DEFAULT '', environment TEXT NOT NULL DEFAULT '', category TEXT, recommended_category TEXT, recommended_queue TEXT, ai_summary TEXT, fallback_reason TEXT, status TEXT NOT NULL CHECK(status IN ('new','in_queue','in_progress','waiting_reporter','resolved','closed')), created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now(), deleted_at TIMESTAMPTZ);
CREATE INDEX tickets_org_created_idx ON tickets(organization_id,created_at DESC);
CREATE INDEX tickets_org_reporter_idx ON tickets(organization_id,reporter_id,created_at DESC);
CREATE TABLE ticket_events (id UUID PRIMARY KEY DEFAULT gen_random_uuid(), organization_id UUID NOT NULL REFERENCES organizations(id), ticket_id UUID NOT NULL REFERENCES tickets(id) ON DELETE CASCADE, actor_id UUID REFERENCES users(id), event_type TEXT NOT NULL, old_value TEXT, new_value TEXT, created_at TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE INDEX ticket_events_org_ticket_idx ON ticket_events(organization_id,ticket_id,created_at);
-- +goose Down
DROP TABLE IF EXISTS ticket_events;
DROP TABLE IF EXISTS tickets;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS organizations;
