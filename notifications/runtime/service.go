package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync/atomic"
)

type IndexerProbe interface {
	ChainID(context.Context) (uint64, error)
	Ready(context.Context) error
}

type Service struct {
	cfg                   Config
	probe                 IndexerProbe
	ready                 atomic.Bool
	deliveryAPI           *DeliveryAPI
	growNotice            http.Handler
	liftdNotice           http.Handler
	doobrNotice           http.Handler
	smokeNotice           http.Handler
	shutterBudNotice      http.Handler
	smokeDevices          http.Handler
	shutterBudDevices     http.Handler
	doobTubeSubscriptions *CreatorSubscriptions
	reeferNotice          *ReeferNotices
}

func NewService(cfg Config, probe IndexerProbe) (*Service, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if probe == nil {
		return nil, errors.New("indexer probe is required")
	}
	return &Service{cfg: cfg, probe: probe}, nil
}

func (s *Service) Qualify(ctx context.Context) error {
	actualChainID, err := s.probe.ChainID(ctx)
	if err != nil {
		s.ready.Store(false)
		return fmt.Errorf("indexer chain identity unavailable: %w", err)
	}
	if actualChainID != s.cfg.ChainID {
		s.ready.Store(false)
		return fmt.Errorf("wrong chain: configured=%d actual=%d", s.cfg.ChainID, actualChainID)
	}
	if err := s.probe.Ready(ctx); err != nil {
		s.ready.Store(false)
		return fmt.Errorf("indexer notification boundary unavailable: %w", err)
	}
	s.ready.Store(true)
	return nil
}

// ConfigureDeliveryAPI is startup-only. A nil or unqualified API is never mounted.
func (s *Service) ConfigureDeliveryAPI(api *DeliveryAPI) error {
	if api == nil {
		return errors.New("qualified delivery API required")
	}
	if s.deliveryAPI != nil {
		return errors.New("delivery API already configured")
	}
	s.deliveryAPI = api
	return nil
}
func (s *Service) ConfigureGrowNotice(h http.Handler) error {
	if h == nil || s.growNotice != nil {
		return errors.New("invalid Grow notice configuration")
	}
	s.growNotice = h
	return nil
}
func (s *Service) ConfigureLiftdNotice(h http.Handler) error {
	if h == nil || s.liftdNotice != nil {
		return errors.New("invalid LIFTd notice configuration")
	}
	s.liftdNotice = h
	return nil
}
func (s *Service) ConfigureDOOBrNotice(h http.Handler) error {
	if h == nil || s.doobrNotice != nil {
		return errors.New("invalid DOOBr notice configuration")
	}
	s.doobrNotice = h
	return nil
}
func (s *Service) ConfigureSmokeSignalsDevices(h http.Handler) error {
	if h == nil || s.smokeDevices != nil {
		return errors.New("invalid SmokeSignals devices configuration")
	}
	s.smokeDevices = h
	return nil
}
func (s *Service) ConfigureShutterBudDevices(h http.Handler) error {
	if h == nil || s.shutterBudDevices != nil {
		return errors.New("invalid ShutterBud devices configuration")
	}
	s.shutterBudDevices = h
	return nil
}
func (s *Service) ConfigureShutterBudNotice(h http.Handler) error {
	if h == nil || s.shutterBudNotice != nil {
		return errors.New("invalid ShutterBud notice configuration")
	}
	s.shutterBudNotice = h
	return nil
}
func (s *Service) ConfigureSmokeSignalsNotice(h http.Handler) error {
	if h == nil || s.smokeNotice != nil {
		return errors.New("invalid SmokeSignals notice configuration")
	}
	s.smokeNotice = h
	return nil
}
func (s *Service) ConfigureDoobTubeSubscriptions(h *CreatorSubscriptions) error {
	if h == nil || h.chain != s.cfg.ChainID || s.doobTubeSubscriptions != nil {
		return errors.New("invalid DoobTube subscriptions configuration")
	}
	s.doobTubeSubscriptions = h
	return nil
}
func (s *Service) ConfigureReeferNotices(h *ReeferNotices) error {
	if h == nil || s.reeferNotice != nil || h.chain != s.cfg.ChainID {
		return errors.New("invalid ReeferReview notification configuration")
	}
	s.reeferNotice = h
	return nil
}
func (s *Service) Handler() http.Handler {
	mux := http.NewServeMux()
	if s.reeferNotice != nil {
		h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !s.ready.Load() {
				http.Error(w, "not ready", 503)
				return
			}
			s.reeferNotice.ServeHTTP(w, r)
		})
		mux.Handle("/v1/internal/reefer-review/notifications/", h)
		mux.Handle("/v1/reefer-review/notifications/", h)
	}
	if s.doobTubeSubscriptions != nil {
		h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !s.ready.Load() {
				writeJSON(w, 503, map[string]string{"error": "not_ready"})
				return
			}
			s.doobTubeSubscriptions.ServeHTTP(w, r)
		})
		mux.Handle("GET /v1/doobtube/capabilities", h)
		mux.Handle("GET /v1/doobtube/subscriptions", h)
		mux.Handle("POST /v1/doobtube/subscriptions", h)
		mux.Handle("DELETE /v1/doobtube/subscriptions/{id}", h)
		mux.Handle("GET /v1/doobtube/subscriptions/{id}/notices", h)
	}
	mux.HandleFunc("POST /v1/bnb/communication", s.bnb)
	if s.smokeDevices != nil {
		mux.Handle("POST /v1/smoke-signals/devices", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !s.ready.Load() {
				writeJSON(w, 503, map[string]string{"error": "not_ready"})
				return
			}
			s.smokeDevices.ServeHTTP(w, r)
		}))
	}
	if s.shutterBudDevices != nil {
		mux.Handle("POST /v1/shutterbud/devices", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !s.ready.Load() {
				writeJSON(w, 503, map[string]string{"error": "not_ready"})
				return
			}
			s.shutterBudDevices.ServeHTTP(w, r)
		}))
	}
	if s.shutterBudNotice != nil {
		mux.Handle("POST /v1/shutterbud/notifications", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !s.ready.Load() {
				writeJSON(w, 503, map[string]string{"error": "not_ready"})
				return
			}
			s.shutterBudNotice.ServeHTTP(w, r)
		}))
	}
	if s.smokeNotice != nil {
		mux.Handle("POST /v1/smoke-signals/notifications", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !s.ready.Load() {
				writeJSON(w, 503, map[string]string{"error": "not_ready"})
				return
			}
			s.smokeNotice.ServeHTTP(w, r)
		}))
	}
	if s.doobrNotice != nil {
		mux.Handle("POST /v1/doobr/communications", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !s.ready.Load() {
				writeJSON(w, 503, map[string]string{"error": "not_ready"})
				return
			}
			s.doobrNotice.ServeHTTP(w, r)
		}))
	}
	if s.growNotice != nil {
		mux.Handle("POST /v1/grow/notifications", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !s.ready.Load() {
				writeJSON(w, 503, map[string]string{"error": "not_ready"})
				return
			}
			s.growNotice.ServeHTTP(w, r)
		}))
	}
	if s.liftdNotice != nil {
		h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !s.ready.Load() {
				writeJSON(w, 503, map[string]string{"error": "not_ready"})
				return
			}
			s.liftdNotice.ServeHTTP(w, r)
		})
		mux.Handle("POST /v1/liftd/communications", h)
		mux.Handle("GET /internal/liftd-ready", h)
	}
	if s.deliveryAPI != nil {
		mux.Handle("/v1/deliveries", s.readyDeliveryHandler())
		mux.Handle("/v1/deliveries/", s.readyDeliveryHandler())
	}
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"service":   "420Notifications",
			"status":    "ok",
			"canonical": false,
		})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, _ *http.Request) {
		if !s.ready.Load() {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{
				"service": "420Notifications",
				"ready":   false,
			})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"service": "420Notifications",
			"ready":   true,
		})
	})
	return mux
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (s *Service) readyDeliveryHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.ready.Load() {
			apiReply(w, http.StatusServiceUnavailable, map[string]string{"error": "not_ready"})
			return
		}
		s.deliveryAPI.ServeHTTP(w, r)
	})
}
