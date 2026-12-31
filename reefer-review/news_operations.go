package reeferreview

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const feedOperationsSchema = "420-reefer-review-feed-operations-v1"

type FeedSourceHealth struct {
	ConfigDigest        string    `json:"config_digest,omitempty"`
	Enabled             bool      `json:"enabled"`
	State               string    `json:"state"`
	Stale               bool      `json:"stale"`
	SourceID            string    `json:"source_id"`
	LastAttempt         time.Time `json:"last_attempt,omitempty"`
	LastSuccess         time.Time `json:"last_success,omitempty"`
	NextAttempt         time.Time `json:"next_attempt,omitempty"`
	ETag                string    `json:"etag,omitempty"`
	LastModified        string    `json:"last_modified,omitempty"`
	ConsecutiveFailures int       `json:"consecutive_failures"`
	CircuitOpenUntil    time.Time `json:"circuit_open_until,omitempty"`
	LastError           string    `json:"last_error,omitempty"`
	LastNotModified     bool      `json:"last_not_modified"`
}

type feedOperationsDisk struct {
	Schema  string                      `json:"schema"`
	Sources map[string]FeedSourceHealth `json:"sources"`
}

// FeedOperations is an owner-controlled, serialized checkpoint store. It is deliberately
// not an authorization source and never overrides canonical publication metadata.
type FeedOperations struct {
	Path        string
	Sources     NewsSourceRegistry
	SourcesPath string
	Ingestor    NewsIngestor
	Now         func() time.Time
}

func (o *FeedOperations) clock() time.Time {
	if o.Now != nil {
		return o.Now().UTC()
	}
	return time.Now().UTC()
}

func (o *FeedOperations) load() (feedOperationsDisk, error) {
	data := feedOperationsDisk{Schema: feedOperationsSchema, Sources: map[string]FeedSourceHealth{}}
	raw, err := os.ReadFile(o.Path)
	if errors.Is(err, os.ErrNotExist) {
		return data, nil
	}
	if err != nil {
		return data, err
	}
	if err = json.Unmarshal(raw, &data); err != nil {
		return data, err
	}
	if data.Schema != feedOperationsSchema || data.Sources == nil {
		return data, ErrInvalidInput
	}
	for id, h := range data.Sources {
		if id == "" || h.SourceID != id || h.ConsecutiveFailures < 0 {
			return data, ErrInvalidInput
		}
	}
	return data, nil
}

func (o *FeedOperations) save(data feedOperationsDisk) error { return persistNewsJSON(o.Path, data) }
func persistNewsJSON(path string, data any) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".reefer-feed-ops-*")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	defer f.Close()
	if err = f.Chmod(0600); err != nil {
		return err
	}
	if _, err = f.Write(raw); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	if err = os.Rename(name, path); err != nil {
		return err
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}

func (o *FeedOperations) registry() (NewsSourceRegistry, error) {
	if o == nil || o.Path == "" || o.Ingestor.Store == nil {
		return NewsSourceRegistry{}, ErrInvalidInput
	}
	if o.SourcesPath != "" {
		return LoadNewsSourceRegistry(o.SourcesPath)
	}
	return o.Sources, ValidateNewsSourceRegistry(o.Sources)
}

func (o *FeedOperations) Health(ctx context.Context) ([]FeedSourceHealth, error) {
	registry, err := o.registry()
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	state, err := o.load()
	if err != nil {
		return nil, err
	}
	out := make([]FeedSourceHealth, 0, len(registry.Sources))
	for _, src := range registry.Sources {
		h := currentFeedHealth(state.Sources[src.ID], src, o.clock())
		out = append(out, h)
	}
	return out, nil
}

// PollDue applies per-source cadence, exponential backoff and a bounded circuit
// breaker. Checkpoints are persisted after each source attempt, including 304s.
func (o *FeedOperations) PollDue(ctx context.Context) ([]NewsIngestStats, error) {
	if o == nil || o.Path == "" {
		return nil, ErrInvalidInput
	}
	if o.SourcesPath != "" {
		p, _ := filepath.Abs(o.Path)
		q, _ := filepath.Abs(o.SourcesPath)
		if p == q {
			return nil, ErrInvalidInput
		}
	}
	unlock, err := lockNewsFile(ctx, o.Path)
	if err != nil {
		return nil, err
	}
	defer unlock()
	registry, err := o.registry()
	if err != nil {
		return nil, err
	}
	state, err := o.load()
	if err != nil {
		return nil, err
	}
	now := o.clock()
	var stats []NewsIngestStats
	var failures []error
	for _, src := range registry.EnabledSources() {
		if err := ctx.Err(); err != nil {
			return stats, err
		}
		now = o.clock()
		h := currentFeedHealth(state.Sources[src.ID], src, now)
		if now.Before(h.NextAttempt) || now.Before(h.CircuitOpenUntil) {
			if h.Stale || h.ConsecutiveFailures > 0 {
				failures = append(failures, fmt.Errorf("source %s: %s", src.ID, h.State))
			}
			continue
		}
		now = o.clock()
		h.LastAttempt = now
		entries, etag, modified, notModified, fetchErr := o.Ingestor.Fetcher.FetchConditional(ctx, src, h.ETag, h.LastModified)
		if ctx.Err() != nil {
			return stats, ctx.Err()
		}
		// Serialize policy readback and ingestion against source administration.
		// Do not admit a fetched batch under a superseded source definition.
		release := func() {}
		if o.SourcesPath != "" {
			release, err = lockNewsFile(ctx, o.SourcesPath)
			if err != nil {
				return stats, err
			}
		}
		latest, err := o.registry()
		if err != nil {
			release()
			return stats, err
		}
		unchanged := false
		for _, v := range latest.Sources {
			if v == src {
				unchanged = true
				break
			}
		}
		if !unchanged {
			release()
			continue
		}
		if fetchErr == nil && !notModified {
			items := make([]ExternalNewsItem, 0, len(entries))
			for _, entry := range entries {
				item, e := normalizeNewsEntry(src, entry, now)
				if e == nil {
					items = append(items, item)
				}
			}
			var result NewsIngestStats
			result, fetchErr = o.Ingestor.Store.UpsertMany(ctx, items)
			result.SourceID = src.ID
			result.Fetched = len(entries)
			result.Rejected += len(entries) - len(items)
			if fetchErr == nil {
				stats = append(stats, result)
			}
		}
		release()
		now = o.clock()
		if fetchErr != nil {
			h.LastNotModified = false
			h.ConsecutiveFailures++
			h.LastError = fetchErr.Error()
			if len(h.LastError) > 256 {
				h.LastError = h.LastError[:256]
			}
			delay := time.Minute
			for n := 1; n < h.ConsecutiveFailures && delay < time.Hour; n++ {
				delay *= 2
			}
			if delay > time.Hour {
				delay = time.Hour
			}
			h.NextAttempt = now.Add(delay)
			if h.ConsecutiveFailures >= 5 {
				h.CircuitOpenUntil = now.Add(time.Hour)
			}
			failures = append(failures, fmt.Errorf("source %s: %w", src.ID, fetchErr))
		} else {
			h.ConsecutiveFailures = 0
			h.LastError = ""
			h.CircuitOpenUntil = time.Time{}
			h.LastSuccess = now
			h.LastNotModified = notModified
			h.NextAttempt = now.Add(time.Duration(src.PollIntervalMinutes) * time.Minute)
			if !notModified {
				h.ETag = etag
				h.LastModified = modified
			}
		}
		if fetchErr != nil {
			operationalHTTPLogger.Warn("reefer_rss", "source", src.ID, "result", "failed", "failures", h.ConsecutiveFailures, "next_attempt", h.NextAttempt, "action", "review source health and retry schedule")
		} else if notModified {
			operationalHTTPLogger.Info("reefer_rss", "source", src.ID, "result", "not_modified", "next_attempt", h.NextAttempt)
		} else if len(stats) > 0 && stats[len(stats)-1].SourceID == src.ID {
			s := stats[len(stats)-1]
			operationalHTTPLogger.Info("reefer_rss", "source", src.ID, "result", "success", "fetched", s.Fetched, "visible", s.Visible, "rejected", s.Rejected, "inserted", s.Inserted, "updated", s.Updated, "duplicates", s.Duplicate)
		}
		h = currentFeedHealth(h, src, o.clock())
		state.Sources[src.ID] = h
		if err := o.save(state); err != nil {
			return stats, err
		}
	}
	return stats, errors.Join(failures...)
}

func (o *FeedOperations) Run(ctx context.Context, interval time.Duration) error {
	if interval < time.Second {
		return ErrInvalidInput
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if _, err := o.PollDue(ctx); err != nil {
			operationalHTTPLogger.Warn("reefer_rss_poll_failed", "action", "review source checkpoint and retry schedule")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func currentFeedHealth(h FeedSourceHealth, src NewsSource, now time.Time) FeedSourceHealth {
	raw, _ := json.Marshal(src)
	digest := newsURLHash(string(raw))
	if h.ConfigDigest != digest {
		h = FeedSourceHealth{SourceID: src.ID, ConfigDigest: digest}
	}
	h.Enabled = src.Enabled
	h.Stale = h.LastSuccess.IsZero() || now.Sub(h.LastSuccess) > 2*time.Duration(src.PollIntervalMinutes)*time.Minute
	switch {
	case !src.Enabled:
		h.State = "disabled"
	case now.Before(h.CircuitOpenUntil):
		h.State = "circuit-open"
	case h.ConsecutiveFailures > 0:
		h.State = "backoff"
	case h.LastSuccess.IsZero():
		h.State = "pending"
	case h.Stale:
		h.State = "stale"
	default:
		h.State = "fresh"
	}
	return h
}
