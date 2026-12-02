package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

const maxActivePreviews = 64

var ErrPreviewQueueFull = errors.New("preview queue is busy")

type PreviewJob struct {
	ID             string
	OwnerID        string
	SID            string
	RequestedRole  string
	TemplateSource string
	PeriodStart    time.Time
}

type PreviewRecord struct {
	State string
	PDF   []byte
}

func (s *Store) CreatePreview(ctx context.Context, job PreviewJob) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin preview creation: %w", err)
	}
	defer tx.Rollback()

	var lockResult any
	if err := tx.QueryRowContext(ctx, `SELECT pg_advisory_xact_lock(hashtext('payslip_portal_preview_queue'))`).Scan(&lockResult); err != nil {
		return fmt.Errorf("lock preview queue: %w", err)
	}
	var active int
	if err := tx.QueryRowContext(ctx, `
		SELECT count(*) FROM preview_jobs
		WHERE state IN ('queued', 'processing') AND expires_at > now()`).Scan(&active); err != nil {
		return fmt.Errorf("count active previews: %w", err)
	}
	if active >= maxActivePreviews {
		return ErrPreviewQueueFull
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO preview_jobs (
			id, owner_id, session_id, requested_role,
			template_source, period_start, state, expires_at
		) VALUES ($1, $2, $3, $4, $5, $6, 'queued', now() + interval '15 minutes')`,
		job.ID, job.OwnerID, job.SID, job.RequestedRole,
		job.TemplateSource, job.PeriodStart)
	if err != nil {
		return fmt.Errorf("create preview job: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit preview creation: %w", err)
	}
	return nil
}

func (s *Store) ClaimPreview(ctx context.Context, workerID string) (PreviewJob, error) {
	if workerID == "" {
		return PreviewJob{}, errors.New("worker ID is required")
	}
	var job PreviewJob
	err := s.db.QueryRowContext(ctx, `
		WITH next_job AS (
			SELECT id FROM preview_jobs
			WHERE state = 'queued' AND expires_at > now()
			ORDER BY created_at, id
			FOR UPDATE SKIP LOCKED
			LIMIT 1
		)
		UPDATE preview_jobs AS jobs
		SET state = 'processing', worker_id = $1,
		    lease_until = now() + interval '2 minutes', updated_at = now()
		FROM next_job
		WHERE jobs.id = next_job.id
		RETURNING jobs.id, jobs.owner_id, jobs.session_id,
		          jobs.requested_role, jobs.template_source, jobs.period_start`, workerID).Scan(
		&job.ID, &job.OwnerID, &job.SID, &job.RequestedRole,
		&job.TemplateSource, &job.PeriodStart,
	)
	if err != nil {
		return PreviewJob{}, fmt.Errorf("claim preview job: %w", err)
	}
	return job, nil
}

func (s *Store) ExtendPreviewLease(ctx context.Context, id, workerID string) error {
	if workerID == "" {
		return errors.New("worker ID is required")
	}
	result, err := s.db.ExecContext(ctx, `
		UPDATE preview_jobs
		SET lease_until = now() + interval '2 minutes', updated_at = now()
		WHERE id = $1 AND worker_id = $2 AND state = 'processing'
		  AND expires_at > now()`, id, workerID)
	if err != nil {
		return fmt.Errorf("extend preview lease: %w", err)
	}
	return requireUpdatedRow(result, "extend preview lease")
}

func (s *Store) CompletePreview(ctx context.Context, id, workerID string, pdf []byte, state string) error {
	if workerID == "" {
		return errors.New("worker ID is required")
	}
	if state != "ready" && state != "failed" {
		return fmt.Errorf("invalid preview state %q", state)
	}
	if state == "ready" && len(pdf) == 0 {
		return errors.New("ready preview requires PDF data")
	}
	if state == "failed" {
		pdf = nil
	}
	result, err := s.db.ExecContext(ctx, `
		UPDATE preview_jobs
		SET state = $3, pdf = $4, worker_id = NULL,
		    lease_until = NULL, updated_at = now()
		WHERE id = $1 AND worker_id = $2 AND state = 'processing'
		  AND expires_at > now()`, id, workerID, state, pdf)
	if err != nil {
		return fmt.Errorf("complete preview job: %w", err)
	}
	return requireUpdatedRow(result, "complete preview job")
}

func requireUpdatedRow(result sql.Result, operation string) error {
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s result: %w", operation, err)
	}
	if affected == 0 {
		return fmt.Errorf("%s: %w", operation, sql.ErrNoRows)
	}
	return nil
}

func (s *Store) GetPreview(ctx context.Context, id, userID string) (PreviewRecord, error) {
	var record PreviewRecord
	err := s.db.QueryRowContext(ctx, `
		SELECT state, pdf FROM preview_jobs
		WHERE id = $1 AND owner_id = $2 AND expires_at > now()`, id, userID).Scan(
		&record.State, &record.PDF,
	)
	if err != nil {
		return PreviewRecord{}, fmt.Errorf("get preview: %w", err)
	}
	return record, nil
}

func (s *Store) GetPreviewStatus(ctx context.Context, id, userID string) (string, error) {
	var state string
	err := s.db.QueryRowContext(ctx, `
		SELECT state FROM preview_jobs
		WHERE id = $1 AND owner_id = $2 AND expires_at > now()`, id, userID).Scan(&state)
	if err != nil {
		return "", fmt.Errorf("get preview status: %w", err)
	}
	return state, nil
}

func (s *Store) PrunePreviews(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM preview_jobs WHERE expires_at <= now()`); err != nil {
		return fmt.Errorf("prune expired previews: %w", err)
	}
	return nil
}

func (s *Store) RequeueProcessing(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, `
		UPDATE preview_jobs
		SET state = 'queued', worker_id = NULL,
		    lease_until = NULL, updated_at = now()
		WHERE state = 'processing' AND expires_at > now()
		  AND (lease_until IS NULL OR lease_until <= now())`); err != nil {
		return fmt.Errorf("requeue interrupted previews: %w", err)
	}
	return nil
}
