package httpapi

import (
	"net/http"
	"sync"
	"time"
)

// ProductionLimiter bounds work per origin process, independent of proxy identity.
type ProductionLimiter struct {
	mu      sync.Mutex
	tokens  float64
	updated time.Time
}

const requestsPerSecond = 120
const requestBurst = 240

func (l *ProductionLimiter) Allow(r *http.Request) (bool, time.Duration) {
	if r.URL.Path == "/health" || r.URL.Path == "/ready" {
		return true, 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	if l.updated.IsZero() {
		l.tokens = requestBurst
	} else {
		l.tokens = min(requestBurst, l.tokens+now.Sub(l.updated).Seconds()*requestsPerSecond)
	}
	l.updated = now
	if l.tokens < 1 {
		return false, time.Second
	}
	l.tokens--
	return true, 0
}
