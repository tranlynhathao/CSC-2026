package portal

import (
	"net/http"
	"sort"
	"strconv"
	"time"

	"payslip_portal/internal/payroll"
	"payslip_portal/internal/store"
)

const payHistoryMonths = 6

type payHistoryEntry struct {
	Period          string `json:"period"`
	PeriodStart     string `json:"period_start"`
	PaidOn          string `json:"paid_on"`
	GrossCents      int64  `json:"gross_cents"`
	DeductionsCents int64  `json:"deductions_cents"`
	NetCents        int64  `json:"net_cents"`
	Status          string `json:"status"`
}

type payrollOverviewResponse struct {
	PayHistory         []payHistoryEntry       `json:"pay_history"`
	YearToDate         payroll.Totals          `json:"year_to_date"`
	DeductionBreakdown []payroll.DeductionLine `json:"deduction_breakdown"`
	PayCalendar        []payroll.CalendarEvent `json:"pay_calendar"`
	Profile            payroll.Profile         `json:"profile"`
}

type payrollHistoryResponse struct {
	PayHistory     []payHistoryEntry `json:"pay_history"`
	AvailableYears []int             `json:"available_years"`
}

type payrollDeductionsResponse struct {
	YearToDate         payroll.Totals          `json:"year_to_date"`
	DeductionBreakdown []payroll.DeductionLine `json:"deduction_breakdown"`
}

func writePayrollLookupError(w http.ResponseWriter, err error) {
	if store.IsNotFound(err) {
		writeError(w, http.StatusNotFound, "payroll account unavailable")
		return
	}
	writeServerError(w, err)
}

func payHistoryEntryFromDomain(statement payroll.Statement) payHistoryEntry {
	deductions := statement.TaxCents + statement.BenefitsCents
	return payHistoryEntry{
		Period:          statement.PeriodStart.Format("January 2006"),
		PeriodStart:     statement.PeriodStart.Format("2006-01-02"),
		PaidOn:          statement.PaidOn.Format("2006-01-02"),
		GrossCents:      statement.GrossCents,
		DeductionsCents: deductions,
		NetCents:        statement.GrossCents - deductions,
		Status:          "Paid",
	}
}

func (a *app) payrollOverview(w http.ResponseWriter, r *http.Request, session *sessionContext) {
	data, err := a.db.GetPayroll(r.Context(), session.UserID)
	if err != nil {
		writePayrollLookupError(w, err)
		return
	}
	now := time.Now()
	totals, breakdown := payroll.YearToDate(data.Statements, now.UTC().Year())
	response := payrollOverviewResponse{
		PayHistory:         make([]payHistoryEntry, 0, payHistoryMonths),
		YearToDate:         totals,
		DeductionBreakdown: breakdown,
		PayCalendar:        payroll.UpcomingCalendar(data.Schedule, now),
		Profile:            data.Profile,
	}
	for i, statement := range data.Statements {
		if i == payHistoryMonths {
			break
		}
		response.PayHistory = append(response.PayHistory, payHistoryEntryFromDomain(statement))
	}
	writeJSON(w, http.StatusOK, response)
}

func (a *app) payrollHistory(w http.ResponseWriter, r *http.Request, session *sessionContext) {
	year := 0
	if raw := r.URL.Query().Get("year"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if len(raw) != 4 || err != nil || parsed < 2000 || parsed > 2100 {
			writeError(w, http.StatusBadRequest, "year must be a four-digit year")
			return
		}
		year = parsed
	}
	statements, err := a.db.ListStatements(r.Context(), session.UserID)
	if err != nil {
		writePayrollLookupError(w, err)
		return
	}
	if len(statements) > payHistoryMonths {
		statements = statements[:payHistoryMonths]
	}
	yearsSeen := make(map[int]struct{})
	history := make([]payHistoryEntry, 0, len(statements))
	for _, statement := range statements {
		statementYear := statement.PaidOn.Year()
		yearsSeen[statementYear] = struct{}{}
		if year == 0 || statementYear == year {
			history = append(history, payHistoryEntryFromDomain(statement))
		}
	}
	years := make([]int, 0, len(yearsSeen))
	for available := range yearsSeen {
		years = append(years, available)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(years)))
	writeJSON(w, http.StatusOK, payrollHistoryResponse{PayHistory: history, AvailableYears: years})
}

func (a *app) payrollDeductions(w http.ResponseWriter, r *http.Request, session *sessionContext) {
	statements, err := a.db.ListStatements(r.Context(), session.UserID)
	if err != nil {
		writePayrollLookupError(w, err)
		return
	}
	totals, breakdown := payroll.YearToDate(statements, time.Now().UTC().Year())
	writeJSON(w, http.StatusOK, payrollDeductionsResponse{
		YearToDate:         totals,
		DeductionBreakdown: breakdown,
	})
}

func (a *app) payrollCalendar(w http.ResponseWriter, r *http.Request, session *sessionContext) {
	schedule, err := a.db.ListSchedule(r.Context(), session.UserID)
	if err != nil {
		writePayrollLookupError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string][]payroll.CalendarEvent{
		"pay_calendar": payroll.UpcomingCalendar(schedule, time.Now()),
	})
}
