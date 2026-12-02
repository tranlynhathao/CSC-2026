package portal

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"

	"payslip_portal/internal/store"
)

type app struct {
	db           *store.Store
	workerID     string
	draftSlots   chan struct{}
	previewWake  chan struct{}
	sessionCodec sessionCodec
}

type Config struct {
	HRBootstrapPassword string
}

func Start(ctx context.Context, db *store.Store, config Config) (http.Handler, error) {
	a := &app{
		db:          db,
		draftSlots:  make(chan struct{}, maxConcurrentDraftPreviews),
		previewWake: make(chan struct{}, 1),
	}
	cookieKey, err := db.SessionKey(ctx)
	if err != nil {
		return nil, err
	}
	a.sessionCodec = sessionCodec{key: cookieKey}
	a.workerID, err = randomHex(12)
	if err != nil {
		return nil, err
	}

	if err := a.seedHR(ctx, config.HRBootstrapPassword, time.Now()); err != nil {
		return nil, err
	}
	if err := db.RequeueProcessing(ctx); err != nil {
		return nil, err
	}
	a.startPreviewWorkers(ctx)
	return a.handler(), nil
}

func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
