package biopage

import (
	"context"
	"net/http"
	"strings"
	"time"

	links "github.com/Linkxtr/laravel-links-go"
)

// BuildViewEventFromHTTP extracts privacy-safe view metadata from an incoming HTTP request.
func BuildViewEventFromHTTP(page *CachedBioPage, r *http.Request, cfg Config) ViewEvent {
	norm := cfg.WithDefaults()
	return ViewEvent{
		BioPageID:  page.ID,
		Handle:     page.Handle,
		CampaignID: cloneInt64Ptr(page.CampaignID),
		TenantID:   cloneStringPtr(page.TenantID),
		ClientIP:   extractClientIP(r),
		UserAgent:  r.UserAgent(),
		Headers:    r.Header.Clone(),
		Referrer:   r.Referer(),
		IsQRScan:   links.IsQRScan(r.URL.Query(), norm.QRQueryParam, norm.QRQueryValue),
		ViewedAt:   time.Now().UTC(),
	}
}

// RecordViewAsync enqueues event for asynchronous geo/device enrichment and persistence.
func (e *Engine) RecordViewAsync(event ViewEvent) {
	if event.ViewedAt.IsZero() {
		event.ViewedAt = time.Now().UTC()
	}
	e.mu.RLock()
	if !e.closed {
		select {
		case e.jobs <- viewTask{event: event}:
		default:
			_ = e.ProcessView(context.Background(), event)
		}
	}
	e.mu.RUnlock()
}

// ProcessView enriches and persists a BioPageView synchronously.
func (e *Engine) ProcessView(ctx context.Context, event ViewEvent) error {
	at := event.ViewedAt
	if at.IsZero() {
		at = time.Now().UTC()
	}
	geo := e.geo.Detect(event.Headers, event.ClientIP)
	device := e.device.Detect(event.UserAgent)
	refDomain := links.ExtractReferrerDomain(event.Referrer)
	var refURL *string
	if trimmed := strings.TrimSpace(event.Referrer); trimmed != "" {
		refURL = &trimmed
	}

	view := &BioPageView{
		BioPageID:      event.BioPageID,
		CampaignID:     event.CampaignID,
		TenantID:       event.TenantID,
		IPHash:         HashIP(event.ClientIP, e.cfg.IPHashSalt, at),
		CountryCode:    geo.CountryCode,
		City:           geo.City,
		DeviceType:     device.DeviceType,
		OS:             device.OS,
		Browser:        device.Browser,
		ReferrerDomain: refDomain,
		ReferrerURL:    refURL,
		IsRobot:        device.IsRobot,
		IsQRScan:       event.IsQRScan,
		CreatedAt:      at,
	}
	return e.store.RecordView(ctx, view)
}

// Flush blocks until all previously queued async view events are persisted or ctx expires.
func (e *Engine) Flush(ctx context.Context) error {
	ch := make(chan struct{})
	e.mu.RLock()
	if e.closed {
		e.mu.RUnlock()
		return nil
	}
	select {
	case e.jobs <- viewTask{flushCh: ch}:
	case <-ctx.Done():
		e.mu.RUnlock()
		return ctx.Err()
	}
	e.mu.RUnlock()

	select {
	case <-ch:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Close drains queued view events and stops the background worker.
func (e *Engine) Close() {
	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return
	}
	e.closed = true
	close(e.jobs)
	e.mu.Unlock()
	<-e.done
}

func (e *Engine) worker() {
	defer close(e.done)
	for task := range e.jobs {
		if task.flushCh != nil {
			close(task.flushCh)
			continue
		}
		_ = e.ProcessView(context.Background(), task.event)
	}
}
