package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"payslip_portal/internal/payroll"
)

func insertPayroll(ctx context.Context, tx *sql.Tx, userID string, data payroll.EmployeePayroll) error {
	profile := data.Profile
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO employee_profiles (
			user_id, employee_number, department, pay_schedule,
			work_location, phone, mailing_address
		) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		userID, profile.EmployeeNumber, profile.Department, profile.PaySchedule,
		profile.WorkLocation, profile.Phone, profile.MailingAddress); err != nil {
		return fmt.Errorf("insert employee profile: %w", err)
	}
	for _, statement := range data.Statements {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO pay_statements (
				user_id, period_start, paid_on, gross_cents, tax_cents, benefits_cents
			) VALUES ($1, $2, $3, $4, $5, $6)`,
			userID, statement.PeriodStart, statement.PaidOn,
			statement.GrossCents, statement.TaxCents, statement.BenefitsCents); err != nil {
			return fmt.Errorf("insert pay statement for %s: %w", statement.PeriodStart.Format("2006-01"), err)
		}
	}
	for position, event := range data.Schedule {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO schedule_events (user_id, position, day, label, kind)
			VALUES ($1, $2, $3, $4, $5)`,
			userID, position, event.Day, event.Label, event.Kind); err != nil {
			return fmt.Errorf("insert schedule event %d: %w", position, err)
		}
	}
	return nil
}

type payrollReader interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

type rowScanner interface {
	Scan(...any) error
}

func (s *Store) GetPayroll(ctx context.Context, userID string) (payroll.EmployeePayroll, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return payroll.EmployeePayroll{}, fmt.Errorf("begin payroll read: %w", err)
	}
	defer tx.Rollback()

	var data payroll.EmployeePayroll
	data.Profile, err = readProfile(ctx, tx, userID)
	if err != nil {
		return payroll.EmployeePayroll{}, err
	}
	data.Statements, err = readStatements(ctx, tx, userID)
	if err != nil {
		return payroll.EmployeePayroll{}, err
	}
	data.Schedule, err = readSchedule(ctx, tx, userID)
	if err != nil {
		return payroll.EmployeePayroll{}, err
	}
	if err := tx.Commit(); err != nil {
		return payroll.EmployeePayroll{}, fmt.Errorf("commit payroll read: %w", err)
	}
	return data, nil
}

func (s *Store) GetProfile(ctx context.Context, userID string) (payroll.Profile, error) {
	return readProfile(ctx, s.db, userID)
}

func readProfile(ctx context.Context, db payrollReader, userID string) (payroll.Profile, error) {
	profile, err := scanProfile(db.QueryRowContext(ctx, `
		SELECT u.name, u.email, p.employee_number, p.department,
		       p.pay_schedule, p.work_location, p.phone, p.mailing_address
		FROM employee_profiles AS p
		JOIN users AS u ON u.id = p.user_id
		WHERE p.user_id = $1`, userID))
	if err != nil {
		return payroll.Profile{}, fmt.Errorf("get payroll profile: %w", err)
	}
	return profile, nil
}

func scanProfile(row rowScanner) (payroll.Profile, error) {
	var profile payroll.Profile
	err := row.Scan(
		&profile.Name, &profile.Email, &profile.EmployeeNumber,
		&profile.Department, &profile.PaySchedule, &profile.WorkLocation,
		&profile.Phone, &profile.MailingAddress,
	)
	return profile, err
}

func (s *Store) ListStatements(ctx context.Context, userID string) ([]payroll.Statement, error) {
	return readStatements(ctx, s.db, userID)
}

func readStatements(ctx context.Context, db payrollReader, userID string) ([]payroll.Statement, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT period_start, paid_on, gross_cents, tax_cents, benefits_cents
		FROM pay_statements WHERE user_id = $1
		ORDER BY period_start DESC`, userID)
	if err != nil {
		return nil, fmt.Errorf("list pay statements: %w", err)
	}
	defer rows.Close()
	statements := make([]payroll.Statement, 0)
	for rows.Next() {
		statement, err := scanStatement(rows)
		if err != nil {
			return nil, fmt.Errorf("scan pay statement: %w", err)
		}
		statements = append(statements, statement)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read pay statements: %w", err)
	}
	return statements, nil
}

func (s *Store) GetStatement(ctx context.Context, userID string, period time.Time) (payroll.Statement, error) {
	var row *sql.Row
	if period.IsZero() {
		row = s.db.QueryRowContext(ctx, `
			SELECT period_start, paid_on, gross_cents, tax_cents, benefits_cents
			FROM pay_statements
			WHERE user_id = $1
			ORDER BY period_start DESC
			LIMIT 1`, userID)
	} else {
		row = s.db.QueryRowContext(ctx, `
			SELECT period_start, paid_on, gross_cents, tax_cents, benefits_cents
			FROM pay_statements
			WHERE user_id = $1 AND period_start = $2::date`,
			userID, period.Format("2006-01-02"))
	}
	statement, err := scanStatement(row)
	if err != nil {
		return payroll.Statement{}, fmt.Errorf("get pay statement: %w", err)
	}
	return statement, nil
}

func scanStatement(row rowScanner) (payroll.Statement, error) {
	var statement payroll.Statement
	err := row.Scan(&statement.PeriodStart, &statement.PaidOn,
		&statement.GrossCents, &statement.TaxCents, &statement.BenefitsCents)
	return statement, err
}

func (s *Store) ListSchedule(ctx context.Context, userID string) ([]payroll.ScheduleEvent, error) {
	return readSchedule(ctx, s.db, userID)
}

func readSchedule(ctx context.Context, db payrollReader, userID string) ([]payroll.ScheduleEvent, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT day, label, kind FROM schedule_events
		WHERE user_id = $1 ORDER BY position`, userID)
	if err != nil {
		return nil, fmt.Errorf("list schedule events: %w", err)
	}
	defer rows.Close()
	events := make([]payroll.ScheduleEvent, 0, 2)
	for rows.Next() {
		var event payroll.ScheduleEvent
		if err := rows.Scan(&event.Day, &event.Label, &event.Kind); err != nil {
			return nil, fmt.Errorf("scan schedule event: %w", err)
		}
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read schedule events: %w", err)
	}
	return events, nil
}

func (s *Store) UpdateContact(ctx context.Context, userID, phone, address string) (payroll.Profile, error) {
	profile, err := scanProfile(s.db.QueryRowContext(ctx, `
		WITH updated AS (
			UPDATE employee_profiles
			SET phone = $2, mailing_address = $3
			WHERE user_id = $1
			RETURNING user_id, employee_number, department, pay_schedule,
			          work_location, phone, mailing_address
		)
		SELECT u.name, u.email, p.employee_number, p.department,
		       p.pay_schedule, p.work_location, p.phone, p.mailing_address
		FROM updated AS p JOIN users AS u ON u.id = p.user_id`, userID, phone, address))
	if err != nil {
		return payroll.Profile{}, fmt.Errorf("update contact details: %w", err)
	}
	return profile, nil
}
