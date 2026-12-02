package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"payslip_portal/internal/payroll"
)

var ErrEmailExists = errors.New("email is already registered")

type User struct {
	ID           string
	Name         string
	Email        string
	PasswordHash []byte
	Role         string
}

func (s *Store) EnsureSeededHR(ctx context.Context, user User, data payroll.EmployeePayroll) error {
	if user.Role != "hr" || len(user.PasswordHash) == 0 {
		return errors.New("seeded HR account requires a role and password")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin HR seed: %w", err)
	}
	defer tx.Rollback()

	var id string
	err = tx.QueryRowContext(ctx, `
		INSERT INTO users (id, name, email, password_hash, role)
		VALUES ($1, $2, lower($3), $4, $5)
		ON CONFLICT (email) DO NOTHING
		RETURNING id`, user.ID, user.Name, user.Email, user.PasswordHash, user.Role).Scan(&id)
	switch {
	case err == nil:
		if err := insertPayroll(ctx, tx, id, data); err != nil {
			return err
		}
	case errors.Is(err, sql.ErrNoRows):
		var role string
		if err := tx.QueryRowContext(ctx, `SELECT role FROM users WHERE email = lower($1)`, user.Email).Scan(&role); err != nil {
			return fmt.Errorf("read existing HR account: %w", err)
		}
		if role != "hr" {
			return fmt.Errorf("seeded account %q has role %q, expected hr", user.Email, role)
		}
	default:
		return fmt.Errorf("insert HR account: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit HR seed: %w", err)
	}
	return nil
}

func (s *Store) CreateEmployee(ctx context.Context, user User, data payroll.EmployeePayroll) error {
	if user.Role != "employee" || len(user.PasswordHash) == 0 {
		return errors.New("employee account requires a role and password")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin employee registration: %w", err)
	}
	defer tx.Rollback()

	err = tx.QueryRowContext(ctx, `
		INSERT INTO users (id, name, email, password_hash, role)
		VALUES ($1, $2, lower($3), $4, $5)
		ON CONFLICT (email) DO NOTHING
		RETURNING id`, user.ID, user.Name, user.Email, user.PasswordHash, user.Role).Scan(&user.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrEmailExists
	}
	if err != nil {
		return fmt.Errorf("insert employee account: %w", err)
	}
	var employeeNumber int64
	if err := tx.QueryRowContext(ctx, `SELECT nextval('employee_number_seq')`).Scan(&employeeNumber); err != nil {
		return fmt.Errorf("allocate employee number: %w", err)
	}
	data.Profile.EmployeeNumber = fmt.Sprintf("EMP-%06d", employeeNumber)
	if err := insertPayroll(ctx, tx, user.ID, data); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit employee registration: %w", err)
	}
	return nil
}

func (s *Store) GetUserByEmail(ctx context.Context, email string) (User, error) {
	var user User
	err := s.db.QueryRowContext(ctx, `
		SELECT id, name, email, password_hash, role
		FROM users WHERE email = lower($1)`, email).Scan(
		&user.ID, &user.Name, &user.Email, &user.PasswordHash, &user.Role,
	)
	if err != nil {
		return User{}, fmt.Errorf("get user by email: %w", err)
	}
	return user, nil
}
