package bnbbridge

import (
 "crypto/subtle"
 "encoding/json"
 "net/http"
 "strings"
 "time"

 "github.com/420integrated/420-integrated/reputation/model"
)

// OperationalHandler exposes the canonical runtime to an independently
// authenticated integration worker; no browser-supplied principal is trusted.
func OperationalHandler(runtime *Runtime, token string)(http.Handler,error){
 if runtime==nil||len(token)<32{return nil,errInvalidOperationalConfig}
 mux:=http.NewServeMux()
 mux.HandleFunc("/v1/internal/bnb/reconcile",func(w http.ResponseWriter,r *http.Request){
  if r.Method!=http.MethodPost{http.Error(w,"method",405);return}
  var input struct{ReviewID string `json:"review_id"`}
  if json.NewDecoder(http.MaxBytesReader(w,r.Body,16384)).Decode(&input)!=nil||!uuid.MatchString(input.ReviewID){http.Error(w,"invalid review",400);return}
  result,err:=runtime.Sync(r.Context(),input.ReviewID)
  if err!=nil{http.Error(w,"reconciliation unavailable",503);return}
  w.Header().Set("Content-Type","application/json")
  json.NewEncoder(w).Encode(result)
 })
 mux.HandleFunc("/v1/internal/bnb/trust",func(w http.ResponseWriter,r *http.Request){
  if r.Method!=http.MethodPost{http.Error(w,"method",405);return}
  var input struct{Subject model.SubjectRef `json:"subject"`;MetricID string `json:"metric_id"`}
  if json.NewDecoder(http.MaxBytesReader(w,r.Body,16384)).Decode(&input)!=nil{http.Error(w,"invalid metric",400);return}
  metric,err:=runtime.Service.ReadTrustMetric(r.Context(),input.Subject,input.MetricID)
  if err!=nil{http.Error(w,"trust unavailable",503);return}
  w.Header().Set("Content-Type","application/json")
  json.NewEncoder(w).Encode(metric)
 })
 return http.TimeoutHandler(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  w.Header().Set("Cache-Control","no-store")
  provided:=strings.TrimPrefix(r.Header.Get("Authorization"),"Bearer ")
  if !strings.HasPrefix(r.Header.Get("Authorization"),"Bearer ")||subtle.ConstantTimeCompare([]byte(provided),[]byte(token))!=1{http.Error(w,"unauthorized",401);return}
  mux.ServeHTTP(w,r)
 }),45*time.Second,"authority timeout"),nil
}
type operationalConfigError struct{}
func(operationalConfigError)Error()string{return "independent runtime and service credential required"}
var errInvalidOperationalConfig error=operationalConfigError{}
