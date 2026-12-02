package payroll

import (
	"sort"
	"time"
)

type Profile struct {
	Name           string `json:"name"`
	Email          string `json:"email"`
	EmployeeNumber string `json:"employee_number"`
	Department     string `json:"department"`
	PaySchedule    string `json:"pay_schedule"`
	WorkLocation   string `json:"work_location"`
	Phone          string `json:"phone"`
	MailingAddress string `json:"mailing_address"`
}

type Statement struct {
	PeriodStart   time.Time
	PaidOn        time.Time
	GrossCents    int64
	TaxCents      int64
	BenefitsCents int64
}

type ScheduleEvent struct {
	Day   int
	Label string
	Kind  string
}

type EmployeePayroll struct {
	Profile    Profile
	Statements []Statement
	Schedule   []ScheduleEvent
}

type Totals struct {
	GrossCents      int64 `json:"gross_cents"`
	DeductionsCents int64 `json:"deductions_cents"`
	NetCents        int64 `json:"net_cents"`
}

type DeductionLine struct {
	Label       string `json:"label"`
	AmountCents int64  `json:"amount_cents"`
}

type CalendarEvent struct {
	Label string `json:"label"`
	Date  string `json:"date"`
	Kind  string `json:"kind"`
}

func UpcomingCalendar(schedule []ScheduleEvent, now time.Time) []CalendarEvent {
	validSchedule := make([]ScheduleEvent, 0, len(schedule))
	for _, event := range schedule {
		if event.Day >= 1 && event.Day <= 31 {
			validSchedule = append(validSchedule, event)
		}
	}
	if len(validSchedule) == 0 {
		return []CalendarEvent{}
	}
	sort.SliceStable(validSchedule, func(i, j int) bool {
		return validSchedule[i].Day < validSchedule[j].Day
	})
	now = now.UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	calendarMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	events := make([]CalendarEvent, 0, 6)
	for offset := 0; len(events) < 6; offset++ {
		month := calendarMonth.AddDate(0, offset, 0)
		lastDay := month.AddDate(0, 1, -1).Day()
		for _, event := range validSchedule {
			date := time.Date(month.Year(), month.Month(), min(event.Day, lastDay), 0, 0, 0, 0, time.UTC)
			if date.Before(today) {
				continue
			}
			events = append(events, CalendarEvent{
				Label: event.Label,
				Date:  date.Format("2006-01-02"),
				Kind:  event.Kind,
			})
			if len(events) == 6 {
				break
			}
		}
	}
	return events
}

func YearToDate(statements []Statement, year int) (Totals, []DeductionLine) {
	var totals Totals
	var taxCents, benefitsCents int64
	for _, statement := range statements {
		if statement.PaidOn.Year() != year {
			continue
		}
		deductions := statement.TaxCents + statement.BenefitsCents
		totals.GrossCents += statement.GrossCents
		totals.DeductionsCents += deductions
		taxCents += statement.TaxCents
		benefitsCents += statement.BenefitsCents
	}
	totals.NetCents = totals.GrossCents - totals.DeductionsCents
	return totals, []DeductionLine{
		{Label: "Tax withholding", AmountCents: taxCents},
		{Label: "Benefits", AmountCents: benefitsCents},
	}
}
