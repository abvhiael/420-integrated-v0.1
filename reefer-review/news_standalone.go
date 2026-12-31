package reeferreview

import (
	"context"
	"crypto/subtle"
	"net/http"
)

type newsAdminContextKey struct{}

func withNewsAdmin(ctx context.Context) context.Context {
	return context.WithValue(ctx, newsAdminContextKey{}, true)
}

func isNewsAdmin(ctx context.Context) bool {
	authorized, _ := ctx.Value(newsAdminContextKey{}).(bool)
	return authorized
}

// NewsOnlyHandler exposes only read-only RSS news APIs and one separately gated
// source-administration API. It never mounts publishing, moderation, Wallet,
// Identity, Rights or other blockchain-facing routes.
func (h HTTP) NewsOnlyHandler() http.Handler {
	return h.NewsOnlyHandlerWithMetrics(&HTTPMetrics{})
}

// NewsOnlyHandlerWithMetrics uses the same runtime-owned telemetry contract.
func (h HTTP) NewsOnlyHandlerWithMetrics(metrics *HTTPMetrics) http.Handler {
	if metrics == nil {
		metrics = &HTTPMetrics{}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		if h.News == nil || h.News.validate() != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "not_ready"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready", "service": "reefer-review-news-only"})
	})
	mux.HandleFunc("/v1/news", h.news)
	mux.HandleFunc("/v1/news/sources", h.newsSources)
	mux.HandleFunc("/v1/news/topics", h.newsTopics)
	mux.HandleFunc("/v1/news/", h.newsItem)
	adminGuard := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if len(h.NewsAdminKey) < 32 {
				writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "SOURCE_ADMIN_DISABLED"})
				return
			}
			token := bearerToken(r.Header.Get("Authorization"))
			if len(r.Header.Values("Authorization")) != 1 || len(token) != len(h.NewsAdminKey) || subtle.ConstantTimeCompare([]byte(token), h.NewsAdminKey) != 1 {
				writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "SOURCE_ADMIN_REQUIRED"})
				return
			}
			next(w, r.WithContext(withNewsAdmin(r.Context())))
		}
	}
	mux.HandleFunc("/v1/admin/news/sources", adminGuard(h.newsAdminSources))
	mux.HandleFunc("/v1/admin/news/health", adminGuard(h.newsAdminHealth))
	return securityResponseHeaders(metrics.Middleware(newAPIRateLimiter(120, 1, 4096).wrap(mux)))
}
