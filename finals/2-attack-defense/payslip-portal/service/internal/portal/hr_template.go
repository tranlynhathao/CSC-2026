package portal

import (
	"crypto/sha256"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"strings"
	"time"

	"payslip_portal/internal/payroll"
	"payslip_portal/internal/payslip"
)

type templateRequest struct {
	Template string `json:"template"`
}

func (a *app) getHRTemplate(w http.ResponseWriter, r *http.Request, _ *sessionContext) {
	flag, err := os.ReadFile("/etc/payslip/flag1")
	if err != nil {
		writeServerError(w, err)
		return
	}
	source, err := a.db.GetTemplate(r.Context())
	if err != nil {
		writeServerError(w, err)
		return
	}
	w.Header().Set("ETag", templateETag(source))
	writeJSON(w, http.StatusOK, map[string]string{"template": source, "flag": strings.TrimSpace(string(flag))})
}

func (a *app) putHRTemplate(w http.ResponseWriter, r *http.Request, _ *sessionContext) {
	var input templateRequest
	if !readJSON(w, r, &input) {
		return
	}
	if strings.TrimSpace(input.Template) == "" {
		writeError(w, http.StatusBadRequest, "template cannot be empty")
		return
	}
	if _, err := template.New("payslip").Parse(input.Template); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if matches := r.Header.Values("If-Match"); len(matches) > 0 {
		current, err := a.db.GetTemplate(r.Context())
		if err != nil {
			writeServerError(w, err)
			return
		}
		currentETag := templateETag(current)
		matched := false
		for _, value := range matches {
			for _, candidate := range strings.Split(value, ",") {
				if candidate = strings.TrimSpace(candidate); candidate == "*" || candidate == currentETag {
					matched = true
					break
				}
			}
			if matched {
				break
			}
		}
		if !matched {
			writeError(w, http.StatusPreconditionFailed, "template has changed")
			return
		}
		updated, err := a.db.SaveTemplateIfCurrent(r.Context(), current, input.Template)
		if err != nil {
			writeServerError(w, err)
			return
		}
		if !updated {
			writeError(w, http.StatusPreconditionFailed, "template has changed")
			return
		}
	} else if err := a.db.SaveTemplate(r.Context(), input.Template); err != nil {
		writeServerError(w, err)
		return
	}
	w.Header().Set("ETag", templateETag(input.Template))
	writeJSON(w, http.StatusOK, map[string]bool{"saved": true})
}

func templateETag(source string) string {
	return fmt.Sprintf("\"%x\"", sha256.Sum256([]byte(source)))
}

func (a *app) previewHRTemplate(w http.ResponseWriter, r *http.Request, session *sessionContext) {
	var input templateRequest
	if !readJSON(w, r, &input) {
		return
	}
	if strings.TrimSpace(input.Template) == "" {
		writeError(w, http.StatusBadRequest, "template cannot be empty")
		return
	}
	select {
	case a.draftSlots <- struct{}{}:
		defer func() { <-a.draftSlots }()
	default:
		writeError(w, http.StatusTooManyRequests, "preview queue is busy")
		return
	}
	profile, err := a.db.GetProfile(r.Context(), session.UserID)
	if err != nil {
		writePayrollLookupError(w, err)
		return
	}
	statement, err := a.db.GetStatement(r.Context(), session.UserID, time.Time{})
	if err != nil {
		writePayrollLookupError(w, err)
		return
	}
	deductionsCents, err := payroll.Calculate(statement.GrossCents)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if deductionsCents < 0 || deductionsCents > statement.GrossCents {
		writeError(w, http.StatusBadRequest, "draft payroll calculation has invalid deductions")
		return
	}
	now := time.Now().UTC()
	periodStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	if now.Day() >= 25 {
		periodStart = periodStart.AddDate(0, 1, 0)
	}
	employee := payslip.Employee{Name: profile.Name, Email: profile.Email, Role: session.User.Role}
	pdf, err := payslip.Render(input.Template, payslip.Input{
		Title:           "Draft Payslip",
		Session:         payslip.Session{SID: session.SID, User: employee},
		Employee:        employee,
		PeriodStart:     periodStart,
		GrossCents:      statement.GrossCents,
		DeductionsCents: deductionsCents,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	servePDF(w, pdf)
}
