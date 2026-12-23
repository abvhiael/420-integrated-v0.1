package complianceauth

import (
 "context"
 "crypto/rand"
 "encoding/hex"
 "encoding/json"
 "sync"
 "time"
)

type r03Collection struct{SourceID string; Slot int64}
type r03Workers struct{
 r *R03Runtime
 owner string
 sources map[string]SourcePolicy
 fetcher *SourceFetcher
 interval time.Duration
}
func newR03Workers(r *R03Runtime)(*r03Workers,error){
 var random [16]byte;if _,e:=rand.Read(random[:]);e!=nil{return nil,ErrR03Dependency}
 sources:=map[string]SourcePolicy{};hosts:=map[string]bool{}
 for _,p:=range r.cfg.Operational.Sources{sources[p.ID]=p;hosts[p.Host]=true}
 return &r03Workers{r:r,owner:"r03-"+hex.EncodeToString(random[:]),sources:sources,fetcher:&SourceFetcher{Client:NewSourceClient(hosts)},interval:time.Duration(r.cfg.Operational.PollSeconds)*time.Second},nil
}
// The random owner is a lease identity, not an authorization credential.
// All mutations still use the independently authenticated role-bound SQL store.
func(w *r03Workers)start(ctx context.Context,wg *sync.WaitGroup){
 for _,kind:=range []string{"COLLECTION","ACTIVATION","OUTBOX"}{
  wg.Add(1);go func(kind string){defer wg.Done();w.loop(ctx,kind)}(kind)
 }
}
func(w *r03Workers)loop(ctx context.Context,kind string){
 ticker:=time.NewTicker(w.interval);defer ticker.Stop()
 var leader C072Leader
 for{
  if ctx.Err()!=nil{return}
  work,cancel:=context.WithTimeout(ctx,35*time.Second)
  allowed,e:=w.r.gate.CanServe(work,w.r.gate.scope,w.r.gate.generation)
  if e!=nil||!allowed{cancel();select{case <-ctx.Done():return;case <-ticker.C:continue}}
  if kind=="OUTBOX"{
   _=DeliverComplianceImpact(work,C072Outbox{Store:w.r.rt.Durable,Owner:w.owner},w.r.broker,time.Now().UTC(),10)
  }else{
   store:=w.r.rt.Durable
   // Renew before claiming. A new process cannot acquire an unexpired lease.
   if leader.Token!=0&&store.RenewLeader(work,leader,90*time.Second)!=nil{leader=C072Leader{}}
   if leader.Token==0{leader,_=store.AcquireLeader(work,kind,w.owner,90*time.Second)}
   if leader.Token!=0{
    switch kind{case "COLLECTION":w.schedule(work);w.collection(work,leader);case "ACTIVATION":w.activation(work,leader)}
   }
  }
  cancel()
  select{case <-ctx.Done():return;case <-ticker.C:}
 }
}
func(w *r03Workers)schedule(ctx context.Context){
 store:=w.r.rt.Durable
 now:=time.Now().UTC()
 for _,p:=range w.sources{
  if ctx.Err()!=nil{return}
  seconds:=int64(p.MinInterval/time.Second)
  slot:=now.Unix()/seconds*seconds
  job:=r03Collection{p.ID,slot};raw,_:=json.Marshal(job);id:="collect-"+Digest(raw)
  var present bool
  if e:=store.DB.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM public.compliance_durable_jobs WHERE scope=$1 AND id=$2)",store.PublicationScope,id).Scan(&present);e!=nil||present{continue}
  // Idempotent deterministic slot identity also survives a cold restart.
  _=store.Enqueue(ctx,id,"COLLECTION",job,time.Unix(slot,0).UTC(),5)
 }
}
func(w *r03Workers)collection(ctx context.Context,l C072Leader){
 s:=w.r.rt.Durable;j,e:=s.Claim(ctx,l,"COLLECTION",time.Minute);if e!=nil{return}
 success:=w.collect(ctx,j)==nil
 if ctx.Err()==nil{_=s.FinishJob(ctx,l,j,success)}
 // On cancellation leave the durable lease intact; its expiry fences the
 // interrupted attempt and permits takeover by another worker.
}
func(w *r03Workers)collect(ctx context.Context,j C072Job)error{
 var v r03Collection
 if c064JSON(j.Payload,&v)!=nil{return ErrUnauthorized}
 p,ok:=w.sources[v.SourceID];if !ok||v.Slot<=0||v.Slot>time.Now().Unix(){return ErrUnauthorized}
 // Source URL, host, byte limit and minimum interval come only from the
 // startup allowlist, never from a queued payload or caller.
 plan,e:=r03Call[struct{AlreadyCommitted bool;ETag,LastModified string}](ctx,w.r.broker,"collection-plan",struct{JobID string;Source SourcePolicy;Slot int64;Lease uint64}{j.ID,p,v.Slot,j.Token})
 if e!=nil{return e};if plan.AlreadyCommitted{return nil}
 snap,e:=w.fetcher.Fetch(ctx,p,plan.ETag,plan.LastModified,time.Now().UTC());if e!=nil{return e}
 // Provider must durably and idempotently retain the snapshot before ACK.
 // Neither fetching nor archive acknowledgement approves a policy.
 if ok,e:=w.r.gate.CanServe(ctx,w.r.gate.scope,w.r.gate.generation);e!=nil||!ok{return ErrR03Dependency}
 return w.r.broker.verify(ctx,"commit-source-snapshot",struct{JobID string;Lease uint64;Snapshot Snapshot}{j.ID,j.Token,snap})
}
func(w *r03Workers)activation(ctx context.Context,l C072Leader){
 s:=w.r.rt.Durable
 ok,e:=w.r.gate.CanServe(ctx,w.r.gate.scope,w.r.gate.generation);if e!=nil||!ok{return}
 j,e:=s.Claim(ctx,l,"ACTIVATION",time.Minute);if e!=nil{return}
 var a C072Activation
 if c064JSON(j.Payload,&a)!=nil||a.Event.KeyID!=w.r.broker.receiptKey{
  if ctx.Err()==nil{_=s.FinishJob(ctx,l,j,false)};return
 }
 // The current receipt/impact signer is independently checked again.
 pub,e:=w.r.broker.PublicKey(ctx,a.Event.KeyID)
 if e==nil{e=s.Activate(ctx,l,j,a,w.r.rt.Publisher,w.r.control,pub)}
 // Successful Activate commits publication, job completion and impact fanout
 // atomically. A failed attempt is fenced and retried under the durable lease.
 if e!=nil&&ctx.Err()==nil{_=s.FinishJob(ctx,l,j,false)}
}
