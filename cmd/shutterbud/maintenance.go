package main

import (
 "context"
 "time"
)

type maintenanceTask struct {
 name string
 budget time.Duration
 run func(context.Context) error
}

// Independent task budgets prevent one failing provider from exhausting the
// deadline of unrelated retention and delivery work. Cycles never overlap.
func runMaintenanceCycle(ctx context.Context,tasks []maintenanceTask,report func(string,error)){
 for _,task:=range tasks{
  if ctx.Err()!=nil{return}
  c,cancel:=context.WithTimeout(ctx,task.budget)
  err:=task.run(c)
  if err==nil{err=c.Err()}
  cancel()
  if err!=nil{report(task.name,err)}
 }
}
func runMaintenanceWorker(ctx context.Context,interval time.Duration,tasks []maintenanceTask,report func(string,error)){
 for ctx.Err()==nil{
  runMaintenanceCycle(ctx,tasks,report)
  if ctx.Err()!=nil{return}
  timer:=time.NewTimer(interval)
  select{case <-ctx.Done():timer.Stop();return;case <-timer.C:}
 }
}
