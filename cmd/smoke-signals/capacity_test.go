package main
import("context";"net/http";"net/http/httptest";"sync";"testing";"time")
func TestSS18AdmissionAndDrain(t *testing.T){
 entered:=make(chan string,publicSlots+mediaSlots+internalSlots)
 release:=make(chan struct{})
 h:=boundedHTTP(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){if _,ok:=r.Context().Deadline();!ok{t.Error("missing request deadline")};entered<-r.URL.Path;<-release;w.WriteHeader(204)}))
 var wg sync.WaitGroup
 launch:=func(path string,n int){for i:=0;i<n;i++{wg.Add(1);go func(){defer wg.Done();w:=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest("GET","https://smokesignals.420integrated.org"+path,nil));if w.Code!=204{t.Error("admitted request",w.Code)}}()};for i:=0;i<n;i++{select{case <-entered:case <-time.After(3*time.Second):t.Fatal("admission timeout")}}}
 defer func(){close(release);wg.Wait()}()
 launch("/api/v1/feed/latest",publicSlots);launch("/api/v1/rich/uploads/id/content",mediaSlots);launch("/api/v1/internal/notification-source",internalSlots)
 for _,p:=range []string{"/api/v1/feed/latest","/api/v1/rich/uploads/id/content","/api/v1/internal/notification-source"}{w:=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest("GET","https://smokesignals.420integrated.org"+p,nil));if w.Code!=503||w.Header().Get("Retry-After")!="1"{t.Fatal("unbounded overload",p,w.Code)}}
}
func TestSS18WorkerCancellation(t *testing.T){
 ctx,cancel:=context.WithCancel(context.Background());defer cancel();var wg sync.WaitGroup;entered:=make(chan struct{});left:=make(chan struct{})
 startWorker(ctx,&wg,time.Hour,true,func(c context.Context){close(entered);<-c.Done();close(left)})
 select{case <-entered:case <-time.After(time.Second):t.Fatal("worker did not start")};cancel()
 select{case <-left:case <-time.After(time.Second):t.Fatal("worker ignored cancellation")};wg.Wait()
}
