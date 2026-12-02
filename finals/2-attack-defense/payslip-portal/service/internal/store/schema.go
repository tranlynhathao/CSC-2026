package store

import (
	"context"
	"fmt"

	"payslip_portal/internal/payslip"
)

func (s *Store) Migrate(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin schema migration: %w", err)
	}
	defer tx.Rollback()

	var lockResult any
	if err := tx.QueryRowContext(ctx, `SELECT pg_advisory_xact_lock(hashtext('payslip_portal_schema'))`).Scan(&lockResult); err != nil {
		return fmt.Errorf("lock schema migration: %w", err)
	}
	for _, phase := range []struct {
		name       string
		statements []string
	}{
		{"tables", schemaTables},
		{"indexes", schemaIndexes},
	} {
		for _, statement := range phase.statements {
			if _, err := tx.ExecContext(ctx, statement); err != nil {
				return fmt.Errorf("migrate %s: %w", phase.name, err)
			}
		}
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO payslip_templates (id, source) VALUES (1, $1)
		ON CONFLICT (id) DO NOTHING`, payslip.DefaultTemplate); err != nil {
		return fmt.Errorf("seed default template: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit schema migration: %w", err)
	}
	return nil
}

var schemaTables = []string{
	`CREATE SEQUENCE IF NOT EXISTS employee_number_seq START WITH 10000`,
	`CREATE TABLE IF NOT EXISTS users (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE CHECK (email = lower(email)),
		password_hash BYTEA NOT NULL,
		role TEXT NOT NULL CHECK (role IN ('employee', 'hr')),
		created_at TIMESTAMPTZ NOT NULL DEFAULT now()
	)`,
	`CREATE TABLE IF NOT EXISTS employee_profiles (
		user_id TEXT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
		employee_number TEXT NOT NULL UNIQUE,
		department TEXT NOT NULL,
		pay_schedule TEXT NOT NULL,
		work_location TEXT NOT NULL,
		phone TEXT NOT NULL DEFAULT '',
		mailing_address TEXT NOT NULL DEFAULT ''
	)`,
	`CREATE TABLE IF NOT EXISTS pay_statements (
		user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		period_start DATE NOT NULL,
		paid_on DATE NOT NULL,
		gross_cents BIGINT NOT NULL CHECK (gross_cents >= 0),
		tax_cents BIGINT NOT NULL CHECK (tax_cents >= 0),
		benefits_cents BIGINT NOT NULL CHECK (benefits_cents >= 0),
		PRIMARY KEY (user_id, period_start)
	)`,
	`CREATE TABLE IF NOT EXISTS schedule_events (
		user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		position INTEGER NOT NULL,
		day INTEGER NOT NULL CHECK (day BETWEEN 1 AND 31),
		label TEXT NOT NULL,
		kind TEXT NOT NULL,
		PRIMARY KEY (user_id, position)
	)`,
	`CREATE TABLE IF NOT EXISTS sessions (
		sid TEXT PRIMARY KEY,
		user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		expires_at TIMESTAMPTZ NOT NULL,
		created_at TIMESTAMPTZ NOT NULL DEFAULT now()
	)`,
	`CREATE TABLE IF NOT EXISTS payslip_templates (
		id SMALLINT PRIMARY KEY CHECK (id = 1),
		source TEXT NOT NULL,
		updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
	)`,
	`CREATE TABLE IF NOT EXISTS preview_jobs (
		id TEXT PRIMARY KEY,
		owner_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		session_id TEXT NOT NULL,
		requested_role TEXT NOT NULL CHECK (requested_role IN ('employee', 'hr')),
		template_source TEXT NOT NULL,
		period_start DATE NOT NULL,
		state TEXT NOT NULL CHECK (state IN ('queued', 'processing', 'ready', 'failed')),
		worker_id TEXT,
		lease_until TIMESTAMPTZ,
		pdf BYTEA,
		created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
		expires_at TIMESTAMPTZ NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS app_secrets (
		name TEXT PRIMARY KEY,
		value BYTEA NOT NULL,
		created_at TIMESTAMPTZ NOT NULL DEFAULT now()
	)`,
}

var schemaIndexes = []string{
	`CREATE INDEX IF NOT EXISTS sessions_expires_at_idx ON sessions (expires_at)`,
	`CREATE INDEX IF NOT EXISTS preview_jobs_queue_idx
		ON preview_jobs (created_at) WHERE state = 'queued'`,
	`CREATE INDEX IF NOT EXISTS preview_jobs_lease_idx
		ON preview_jobs (lease_until) WHERE state = 'processing'`,
	`CREATE INDEX IF NOT EXISTS preview_jobs_expires_at_idx ON preview_jobs (expires_at)`,
}
