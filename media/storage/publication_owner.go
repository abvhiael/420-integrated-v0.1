package storage

import (
 "context"
 "errors"
 "net/http"
 "time"

 "github.com/420integrated/420-integrated/media/api"
)

// RunVideoPublicationOwner is the Media owner's blocking service entry point.
// The caller provides the already-configured secure server, canonical processing
// runtime, trusted provider-owned retirement router and reviewed HTTP serving
// function. It must be called before exposing the handler. It never constructs
// a second Runtime over a provider's existing store or accepts client routing.
func RunVideoPublicationOwner(ctx context.Context, s *api.Server, u *ScopedVideoUploads, r *CanonicalDerivativeRuntime, key [32]byte, interval time.Duration, serve func(context.Context, http.Handler) error, report func(error)) error {
 if ctx == nil || ctx.Err() != nil || s == nil || s.Backend == nil || s.Security == nil || s.Security.Sessions == nil || s.Security.Moderation == nil || s.Security.Moderation.Auth == nil || u == nil || u.placementRetirer == nil || serve == nil || report == nil {
  return unavailable()
 }
 if interval < time.Minute || interval > time.Hour {
  return invalid()
 }
 if _, err := ConfigureVideoPublication(s, u, r, key); err != nil {
  return err
 }
 if err := s.ConfigureScopedUploads(u); err != nil {
  return err
 }
 life, cancel := context.WithCancel(ctx)
 defer cancel()
 finished := make(chan error, 1)
 go func() { finished <- u.RunReconciliation(life, interval, report) }()
 // The trusted serve callback observes life cancellation and returns only
 // after ingress has stopped. Report callbacks must not block reconciliation.
 err := serve(life, s.Handler())
 cancel()
 schedulerErr := <-finished
 if err != nil {
  return err
 }
 if schedulerErr != nil && !errors.Is(schedulerErr, context.Canceled) && !errors.Is(schedulerErr, context.DeadlineExceeded) {
  return schedulerErr
 }
 return ctx.Err()
}
