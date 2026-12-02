package portal

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
	"payslip_portal/internal/payroll"
	"payslip_portal/internal/store"
)

func (a *app) seedHR(ctx context.Context, password string, now time.Time) error {
	const email = "hr@payslip.cscv.com"
	if password != "" && (len(password) < 12 || len(password) > 72) {
		return fmt.Errorf("HR bootstrap password must be 12 to 72 bytes")
	}
	existing, err := a.db.GetUserByEmail(ctx, email)
	if err == nil {
		if existing.Role != "hr" {
			return fmt.Errorf("seeded account %q has role %q, expected hr", email, existing.Role)
		}
		return nil
	}
	if !store.IsNotFound(err) {
		return err
	}
	if password == "" {
		password, err = randomHex(24)
		if err != nil {
			return err
		}
	}
	hrHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	hrID, err := randomHex(16)
	if err != nil {
		return err
	}
	hr := store.User{ID: hrID, Name: "HR Desk", Email: email, PasswordHash: hrHash, Role: "hr"}
	hrPayroll := initialPayroll(payroll.Profile{
		Name: hr.Name, Email: hr.Email, EmployeeNumber: "EMP-00012",
		Department: "People Operations", PaySchedule: "Monthly", WorkLocation: "Ha Noi",
	}, 625000, now)
	return a.db.EnsureSeededHR(ctx, hr, hrPayroll)
}

func initialPayroll(profile payroll.Profile, monthlyGross int64, now time.Time) payroll.EmployeePayroll {
	now = now.UTC()
	latest := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	if now.Day() < 25 {
		latest = latest.AddDate(0, -1, 0)
	}
	record := payroll.EmployeePayroll{
		Profile:    profile,
		Statements: make([]payroll.Statement, 0, payHistoryMonths),
		Schedule: []payroll.ScheduleEvent{
			{Day: 18, Label: "Payroll cutoff", Kind: "cutoff"},
			{Day: 25, Label: "Scheduled payday", Kind: "payday"},
		},
	}
	for i := 0; i < payHistoryMonths; i++ {
		period := latest.AddDate(0, -i, 0)
		record.Statements = append(record.Statements, payroll.Statement{
			PeriodStart:   period,
			PaidOn:        time.Date(period.Year(), period.Month(), 25, 0, 0, 0, 0, time.UTC),
			GrossCents:    monthlyGross,
			TaxCents:      monthlyGross * 15 / 100,
			BenefitsCents: 18750,
		})
	}
	return record
}
