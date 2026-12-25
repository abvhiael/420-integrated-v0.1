package main

import (
 "context"
 "errors"
 "testing"
 "time"
)

func TestSB20MaintenanceIndependentDeadlines(t *testing.T){
 var reported []string
 next:=false
 runMaintenanceCycle(context.Background(),[]maintenanceTask{
  {"provider",5*time.Millisecond,func(c context.Context)error{<-c.Done();return c.Err()}},
  {"retention",time.Second,func(c context.Context)error{next=true;return c.Err()}},
 },func(name string,err error){if !errors.Is(err,context.DeadlineExceeded){t.Fatal(err)};reported=append(reported,name)})
 if !next||len(reported)!=1||reported[0]!="provider"{t.Fatal("unrelated worker starved",reported)}
}
func TestSB20MaintenanceCancellation(t *testing.T){
 ctx,cancel:=context.WithCancel(context.Background())
 defer cancel()
 next:=false
 runMaintenanceCycle(ctx,[]maintenanceTask{
  {"first",time.Second,func(c context.Context)error{cancel();return c.Err()}},
  {"second",time.Second,func(c context.Context)error{next=true;return nil}},
 },func(string,error){})
 if next{t.Fatal("worker started new job after cancellation")}
}
