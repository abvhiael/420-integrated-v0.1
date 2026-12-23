package main

import (
 "context"
 "net/http"
 "strings"
 "sync"
 "time"
)

// Local single-instance admission envelope. Internal callbacks have their
// own small pool so that busy public requests cannot consume all callback
// admissions. Media has a separate pool to bound resident binary buffers.
// Database pool and existing transaction authorization remain authoritative.
const publicSlots=16
const mediaSlots=4
const internalSlots=4
func boundedHTTP(next http.Handler)http.Handler{
 public:=make(chan struct{},publicSlots);media:=make(chan struct{},mediaSlots);internal:=make(chan struct{},internalSlots)
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  p:=r.URL.Path
  if !strings.HasPrefix(p,"/api/")&&!strings.HasPrefix(p,"/420id-api"){next.ServeHTTP(w,r);return}
  pool:=public
  if strings.HasPrefix(p,"/api/v1/internal/"){pool=internal
  }else if strings.HasPrefix(p,"/api/v1/rich/uploads/")||strings.HasPrefix(p,"/api/v1/canonical-media/")||strings.HasSuffix(p,"/avatar")||strings.HasSuffix(p,"/banner"){pool=media}
  select{case pool<-struct{}{}:defer func(){<-pool}()
  default:w.Header().Set("Retry-After","1");w.Header().Set("Cache-Control","no-store");w.Header().Set("X-Content-Type-Options","nosniff");http.Error(w,"Service temporarily busy",http.StatusServiceUnavailable);return}
  ctx,cancel:=context.WithTimeout(r.Context(),55*time.Second);defer cancel()
  next.ServeHTTP(w,r.WithContext(ctx))
 })
}

// One worker per responsibility, never overlapping iterations. Shutdown
// cancels in-flight database/provider operations and waits for their exit.
func startWorker(ctx context.Context,wg *sync.WaitGroup,interval time.Duration,immediate bool,run func(context.Context)){
 wg.Add(1);go func(){defer wg.Done();ticker:=time.NewTicker(interval);defer ticker.Stop()
 if immediate&&ctx.Err()==nil{run(ctx)}
 for{select{case <-ctx.Done():return;case <-ticker.C:if ctx.Err()!=nil{return};run(ctx)}}
 }()
}
