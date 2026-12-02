package portal

import (
	"net/http"
	"strings"
	"unicode"
	"unicode/utf8"

	"payslip_portal/internal/payroll"
)

func (a *app) getProfile(w http.ResponseWriter, r *http.Request, session *sessionContext) {
	profile, err := a.db.GetProfile(r.Context(), session.UserID)
	if err != nil {
		writePayrollLookupError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]payroll.Profile{"profile": profile})
}

func (a *app) putProfile(w http.ResponseWriter, r *http.Request, session *sessionContext) {
	var input struct {
		Phone          *string `json:"phone"`
		MailingAddress *string `json:"mailing_address"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	if input.Phone == nil || input.MailingAddress == nil {
		writeError(w, http.StatusBadRequest, "phone and mailing_address are required")
		return
	}
	phone := strings.TrimSpace(*input.Phone)
	phoneValid := utf8.ValidString(phone) &&
		utf8.RuneCountInString(phone) <= 32 &&
		strings.IndexFunc(phone, unicode.IsControl) == -1
	if !phoneValid {
		writeError(w, http.StatusBadRequest, "phone is invalid")
		return
	}
	address := strings.TrimSpace(*input.MailingAddress)
	addressValid := utf8.ValidString(address) &&
		utf8.RuneCountInString(address) <= 160 &&
		strings.IndexFunc(address, func(r rune) bool {
			return unicode.IsControl(r) && r != '\n'
		}) == -1
	if !addressValid {
		writeError(w, http.StatusBadRequest, "mailing address is invalid")
		return
	}
	profile, err := a.db.UpdateContact(r.Context(), session.UserID, phone, address)
	if err != nil {
		writePayrollLookupError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]payroll.Profile{"profile": profile})
}
