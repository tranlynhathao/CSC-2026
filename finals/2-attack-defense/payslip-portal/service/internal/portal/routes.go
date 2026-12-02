package portal

import (
	"embed"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log"
	"net/http"
)

//go:embed static/*
var staticFiles embed.FS

func (a *app) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/register", a.register)
	mux.HandleFunc("POST /api/login", a.login)
	mux.HandleFunc("POST /api/logout", a.logout)
	mux.HandleFunc("GET /api/me", a.me)
	mux.Handle("GET /api/payroll/overview", a.requireSession(a.payrollOverview))
	mux.Handle("GET /api/payroll/history", a.requireSession(a.payrollHistory))
	mux.Handle("GET /api/payroll/deductions", a.requireSession(a.payrollDeductions))
	mux.Handle("GET /api/payroll/calendar", a.requireSession(a.payrollCalendar))
	mux.Handle("GET /api/profile", a.requireSession(a.getProfile))
	mux.Handle("PUT /api/profile", a.requireSession(a.putProfile))
	mux.Handle("POST /api/previews", a.requireSession(a.requestPreview))
	mux.Handle("GET /api/previews/{id}", a.requireSession(a.previewStatus))
	mux.Handle("GET /api/previews/{id}/pdf", a.requireSession(a.previewPDF))
	mux.Handle("GET /api/hr/template", a.requireRole("hr", a.getHRTemplate))
	mux.Handle("PUT /api/hr/template", a.requireRole("hr", a.putHRTemplate))
	mux.Handle("POST /api/hr/template/preview", a.requireRole("hr", a.previewHRTemplate))

	staticRoot, err := fs.Sub(staticFiles, "static")
	if err != nil {
		panic(err)
	}
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticRoot))))
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		b, err := staticFiles.ReadFile("static/index.html")
		if err != nil {
			http.Error(w, "frontend unavailable", http.StatusInternalServerError)
			return
		}
		_, _ = w.Write(b)
	})
	return mux
}

func readJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 128<<10)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return false
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "expected one JSON value")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeServerError(w http.ResponseWriter, err error) {
	log.Printf("portal storage: %v", err)
	writeError(w, http.StatusServiceUnavailable, "service temporarily unavailable")
}

func writeSessionError(w http.ResponseWriter, err error) {
	if errors.Is(err, errMalformedSession) {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	if errors.Is(err, errInvalidSession) {
		writeError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	writeServerError(w, err)
}
