package bnbbridge

import (
 "context"
 "errors"
 "net/http"
 "sync"

 "github.com/420integrated/420-integrated/reputation/antisybil"
 "github.com/420integrated/420-integrated/reputation/interactions"
 "github.com/420integrated/420-integrated/reputation/model"
 "github.com/420integrated/420-integrated/reputation/repository"
 "github.com/420integrated/420-integrated/reputation/service"
)

// Runtime composes the canonical service with persistent storage and independently
// authenticated authorities. A single process owns the file repository.
type Runtime struct {
 Service *service.Service
 source *Source
 liftd *LiftdSource
 policy PolicyAdapter
 proofs RemoteProofs
 moderator model.SubjectRef
 mu sync.Mutex
}

type RuntimeConfig struct {
 BnBURL, IdentityURL, TrustURL, ProofURL, StorePath string
 LiftdURL, LiftdIdentityURL string
 Moderator model.SubjectRef
 HourlyLimit, DailyLimit uint64
}

type Credentials struct {
 Identity, Trust, Reputation, Liftd, LiftdIdentity func(context.Context)(string,error)
}

func OpenRuntime(config RuntimeConfig, client *http.Client, credentials Credentials)(*Runtime,error){
 if config.StorePath=="" || config.Moderator.Validate()!=nil{return nil,errors.New("persistent store and independent moderator required")}
 identity,err:=NewAuthorityClient(config.IdentityURL,client,credentials.Identity);if err!=nil{return nil,err}
 trust,err:=NewAuthorityClient(config.TrustURL,client,credentials.Trust);if err!=nil{return nil,err}
 proof,err:=NewAuthorityClient(config.ProofURL,client,credentials.Reputation);if err!=nil{return nil,err}
 proofs:=RemoteProofs{Authority:proof}
 source,err:=NewSource(config.BnBURL,client,proofs);if err!=nil{return nil,err}
 store,err:=repository.OpenFileStore(config.StorePath);if err!=nil{return nil,err}
 policy:=PolicyAdapter{Authority:identity}
 guard,err:=antisybil.New(store,policy,antisybil.Config{HourlyLimit:config.HourlyLimit,DailyLimit:config.DailyLimit});if err!=nil{return nil,err}
 var liftd *LiftdSource
 sources:=map[interactions.Kind]interactions.Source{}
 if config.LiftdURL!=""{app,e:=NewAuthorityClient(config.LiftdURL,client,credentials.Liftd);if e!=nil{return nil,e};directory,e:=NewAuthorityClient(config.LiftdIdentityURL,client,credentials.LiftdIdentity);if e!=nil{return nil,e};liftd,e=NewLiftdSource(app,directory);if e!=nil{return nil,e};sources[interactions.KindBooking]=liftd}
 svc,err:=NewReputation(service.Dependencies{Subjects:IdentityAdapter{Authority:identity},Trust:TrustAdapter{Authority:trust},Reviews:store,Delegations:policy,Moderators:policy,AbuseGuard:guard},sources,source);if err!=nil{return nil,err}
 return &Runtime{Service:svc,source:source,liftd:liftd,policy:policy,proofs:proofs,moderator:config.Moderator},nil
}

// Sync is serialized across ingestion and correction to protect canonical
// versions and acknowledgments. Retry after interruption uses the stored review.
func(r *Runtime) Sync(ctx context.Context,id string)(model.Review,error){
 r.mu.Lock();defer r.mu.Unlock()
 if err:=ctx.Err();err!=nil{return model.Review{},err}
 return r.source.Reconcile(ctx,r.Service,r.proofs,id,r.moderator)
}
