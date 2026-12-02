package store

import (
	"context"
	"fmt"
)

func (s *Store) GetTemplate(ctx context.Context) (string, error) {
	var source string
	if err := s.db.QueryRowContext(ctx, `SELECT source FROM payslip_templates WHERE id = 1`).Scan(&source); err != nil {
		return "", fmt.Errorf("get payslip template: %w", err)
	}
	return source, nil
}

func (s *Store) SaveTemplate(ctx context.Context, source string) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO payslip_templates (id, source) VALUES (1, $1)
		ON CONFLICT (id) DO UPDATE SET source = excluded.source, updated_at = now()`, source)
	if err != nil {
		return fmt.Errorf("save payslip template: %w", err)
	}
	return nil
}

func (s *Store) SaveTemplateIfCurrent(ctx context.Context, current, source string) (bool, error) {
	result, err := s.db.ExecContext(ctx, `
		UPDATE payslip_templates SET source = $1, updated_at = now()
		WHERE id = 1 AND source = $2`, source, current)
	if err != nil {
		return false, fmt.Errorf("save payslip template: %w", err)
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("check payslip template update: %w", err)
	}
	return updated == 1, nil
}
