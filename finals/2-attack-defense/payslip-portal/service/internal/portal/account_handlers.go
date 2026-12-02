package portal

import (
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
	"payslip_portal/internal/payroll"
	"payslip_portal/internal/store"
)

type userView struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

type accountResponse struct {
	User userView `json:"user"`
}

type sessionResponse struct {
	Authenticated bool      `json:"authenticated"`
	User          *userView `json:"user,omitempty"`
}

func (a *app) register(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	name := strings.TrimSpace(input.Name)
	if size := utf8.RuneCountInString(name); size < 2 || size > 80 || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		writeError(w, http.StatusBadRequest, "name must contain 2 to 80 characters")
		return
	}
	email := strings.ToLower(strings.TrimSpace(input.Email))
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || len(email) > 254 {
		writeError(w, http.StatusBadRequest, "enter a valid work email")
		return
	}
	if size := len(input.Password); size < 8 || size > 72 {
		writeError(w, http.StatusBadRequest, "password must be 8 to 72 bytes")
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		writeServerError(w, err)
		return
	}
	id, err := randomHex(16)
	if err != nil {
		writeServerError(w, err)
		return
	}
	user := store.User{ID: id, Name: name, Email: email, PasswordHash: hash, Role: "employee"}
	data := initialPayroll(payroll.Profile{
		Name: name, Email: email, Department: "Operations",
		PaySchedule: "Monthly", WorkLocation: "Ha Noi",
	}, 475000, time.Now())
	if err := a.db.CreateEmployee(r.Context(), user, data); err != nil {
		if errors.Is(err, store.ErrEmailExists) {
			writeError(w, http.StatusConflict, "email is already registered")
		} else {
			writeServerError(w, err)
		}
		return
	}
	if err := a.issueSession(w, r, user); err != nil {
		writeServerError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, accountResponse{User: userView{
		Name: user.Name, Email: user.Email, Role: user.Role,
	}})
}

func (a *app) login(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	email := strings.ToLower(strings.TrimSpace(input.Email))
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || len(email) > 254 {
		writeError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}
	if input.Password == "" {
		writeError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}
	user, err := a.db.GetUserByEmail(r.Context(), email)
	if err != nil {
		if store.IsNotFound(err) {
			writeError(w, http.StatusUnauthorized, "invalid email or password")
			return
		}
		writeServerError(w, err)
		return
	}
	if len(user.PasswordHash) == 0 || bcrypt.CompareHashAndPassword(user.PasswordHash, []byte(input.Password)) != nil {
		writeError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}
	if err := a.issueSession(w, r, user); err != nil {
		writeServerError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, accountResponse{User: userView{
		Name: user.Name, Email: user.Email, Role: user.Role,
	}})
}

func (a *app) logout(w http.ResponseWriter, r *http.Request) {
	session, err := a.sessionFromRequest(r)
	switch {
	case err == nil:
		if err := a.db.DeleteSession(r.Context(), session.SID); err != nil {
			writeServerError(w, err)
			return
		}
	case !errors.Is(err, errInvalidSession):
		writeServerError(w, err)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   r.TLS != nil,
		SameSite: http.SameSiteLaxMode,
	})
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *app) me(w http.ResponseWriter, r *http.Request) {
	session, err := a.sessionFromRequest(r)
	if err != nil {
		if errors.Is(err, errInvalidSession) {
			writeJSON(w, http.StatusOK, sessionResponse{Authenticated: false})
			return
		}
		writeServerError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sessionResponse{Authenticated: true, User: &session.User})
}
