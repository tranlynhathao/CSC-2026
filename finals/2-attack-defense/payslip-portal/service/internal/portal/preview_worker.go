package portal

import (
	"context"
	"fmt"
	"log"
	"time"

	"payslip_portal/internal/payslip"
	"payslip_portal/internal/store"
)

const (
	previewWorkers      = 2
	previewPollInterval = 500 * time.Millisecond
	previewErrorRetry   = 3 * time.Second
	cleanupInterval     = time.Minute
)

func (a *app) startPreviewWorkers(ctx context.Context) {
	for i := 0; i < previewWorkers; i++ {
		go a.previewWorker(ctx, fmt.Sprintf("%s-%d", a.workerID, i))
	}
	go a.cleanupWorker(ctx)
}

func (a *app) previewWorker(ctx context.Context, workerID string) {
	ticker := time.NewTicker(previewPollInterval)
	defer ticker.Stop()
	for {
		job, err := a.db.ClaimPreview(ctx, workerID)
		if err == nil {
			a.processPreviewJob(ctx, workerID, job)
			continue
		}
		if !store.IsNotFound(err) {
			if ctx.Err() != nil {
				return
			}
			log.Printf("claim preview: %v", err)
			select {
			case <-ctx.Done():
				return
			case <-time.After(previewErrorRetry):
			}
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-a.previewWake:
		case <-ticker.C:
		}
	}
}

func (a *app) processPreviewJob(ctx context.Context, workerID string, job store.PreviewJob) {
	heartbeatDone := make(chan struct{})
	heartbeatStopped := make(chan struct{})
	go func() {
		defer close(heartbeatStopped)
		a.renewPreviewLease(ctx, job.ID, workerID, heartbeatDone)
	}()
	pdf, renderErr := a.renderPayslipPDF(ctx, job)
	close(heartbeatDone)
	<-heartbeatStopped
	state := "ready"
	if renderErr != nil {
		state = "failed"
		log.Printf("preview %s: %v", job.ID, renderErr)
	}
	if err := a.db.CompletePreview(ctx, job.ID, workerID, pdf, state); err != nil && ctx.Err() == nil {
		log.Printf("complete preview %s: %v", job.ID, err)
	}
}

func (a *app) renewPreviewLease(ctx context.Context, id, workerID string, done <-chan struct{}) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-done:
			return
		case <-ticker.C:
			if err := a.db.ExtendPreviewLease(ctx, id, workerID); err != nil && ctx.Err() == nil {
				log.Printf("renew preview %s lease: %v", id, err)
			}
		}
	}
}

func (a *app) cleanupWorker(ctx context.Context) {
	ticker := time.NewTicker(cleanupInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := a.db.RequeueProcessing(ctx); err != nil && ctx.Err() == nil {
				log.Printf("requeue stale previews: %v", err)
			}
			if err := a.db.PrunePreviews(ctx); err != nil && ctx.Err() == nil {
				log.Printf("prune previews: %v", err)
			}
			if err := a.db.PruneSessions(ctx); err != nil && ctx.Err() == nil {
				log.Printf("prune sessions: %v", err)
			}
		}
	}
}

func (a *app) renderPayslipPDF(ctx context.Context, job store.PreviewJob) ([]byte, error) {
	profile, err := a.db.GetProfile(ctx, job.OwnerID)
	if err != nil {
		return nil, fmt.Errorf("load employee profile: %w", err)
	}
	statement, err := a.db.GetStatement(ctx, job.OwnerID, job.PeriodStart)
	if err != nil {
		return nil, fmt.Errorf("load payroll statement: %w", err)
	}
	deductionsCents := statement.TaxCents + statement.BenefitsCents
	if deductionsCents < 0 || deductionsCents > statement.GrossCents {
		return nil, fmt.Errorf("stored payroll statement has invalid deductions")
	}
	employee := payslip.Employee{Name: profile.Name, Email: profile.Email, Role: job.RequestedRole}
	return payslip.Render(job.TemplateSource, payslip.Input{
		Session:         payslip.Session{SID: job.SID, User: employee},
		Employee:        employee,
		PeriodStart:     statement.PeriodStart,
		GrossCents:      statement.GrossCents,
		DeductionsCents: deductionsCents,
	})
}
