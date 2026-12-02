package portal

import (
	"errors"
	"net/http"
	"time"

	"payslip_portal/internal/store"
)

const maxConcurrentDraftPreviews = 4

type previewStatusResponse struct {
	State    string `json:"state"`
	Download string `json:"download,omitempty"`
}

func (a *app) requestPreview(w http.ResponseWriter, r *http.Request, session *sessionContext) {
	var input struct {
		PeriodStart string `json:"period_start"`
	}
	if r.ContentLength != 0 && !readJSON(w, r, &input) {
		return
	}
	var requestedPeriod time.Time
	if input.PeriodStart != "" {
		parsedPeriod, err := time.Parse("2006-01-02", input.PeriodStart)
		if err != nil || parsedPeriod.Format("2006-01-02") != input.PeriodStart {
			writeError(w, http.StatusBadRequest, "period_start must be YYYY-MM-DD")
			return
		}
		requestedPeriod = parsedPeriod
	}
	statement, err := a.db.GetStatement(r.Context(), session.UserID, requestedPeriod)
	if err != nil {
		if store.IsNotFound(err) {
			if requestedPeriod.IsZero() {
				writeError(w, http.StatusNotFound, "no payslip is available")
			} else {
				writeError(w, http.StatusNotFound, "payslip period not found")
			}
		} else {
			writeServerError(w, err)
		}
		return
	}
	source, err := a.db.GetTemplate(r.Context())
	if err != nil {
		writeServerError(w, err)
		return
	}
	id, err := randomHex(16)
	if err != nil {
		writeServerError(w, err)
		return
	}
	job := store.PreviewJob{
		ID:             id,
		OwnerID:        session.UserID,
		SID:            session.SID,
		RequestedRole:  session.User.Role,
		TemplateSource: source,
		PeriodStart:    statement.PeriodStart,
	}
	if err := a.db.CreatePreview(r.Context(), job); err != nil {
		if errors.Is(err, store.ErrPreviewQueueFull) {
			writeError(w, http.StatusTooManyRequests, "preview queue is busy")
		} else {
			writeServerError(w, err)
		}
		return
	}
	select {
	case a.previewWake <- struct{}{}:
	default:
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"id": id})
}

func (a *app) previewStatus(w http.ResponseWriter, r *http.Request, session *sessionContext) {
	id := r.PathValue("id")
	state, err := a.db.GetPreviewStatus(r.Context(), id, session.UserID)
	if err != nil {
		writePreviewLookupError(w, err)
		return
	}
	if state == "processing" {
		state = "queued"
	}
	result := previewStatusResponse{State: state}
	if state == "ready" {
		result.Download = "/api/previews/" + id + "/pdf"
	}
	writeJSON(w, http.StatusOK, result)
}

func (a *app) previewPDF(w http.ResponseWriter, r *http.Request, session *sessionContext) {
	record, err := a.db.GetPreview(r.Context(), r.PathValue("id"), session.UserID)
	if err != nil {
		writePreviewLookupError(w, err)
		return
	}
	if record.State != "ready" {
		writeError(w, http.StatusConflict, "preview is not ready")
		return
	}
	servePDF(w, record.PDF)
}

func writePreviewLookupError(w http.ResponseWriter, err error) {
	if store.IsNotFound(err) {
		writeError(w, http.StatusNotFound, "preview not found")
		return
	}
	writeServerError(w, err)
}

func servePDF(w http.ResponseWriter, pdf []byte) {
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `inline; filename="payslip-preview.pdf"`)
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(pdf)
}
