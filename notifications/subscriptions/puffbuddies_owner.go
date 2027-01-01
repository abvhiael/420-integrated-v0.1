package subscriptions

// PuffBuddies recipient ownership and consent are established only by a
// signed registration from an independently approved Notifications owner.
// The ordinary PB reader cannot create, change or enumerate subscriptions.
import (
 "crypto/ed25519"
 "encoding/base64"
 "encoding/json"
 "errors"
 "regexp"
 "sync"
 "time"

 "github.com/420integrated/420-integrated/puffbuddies/ownerstate"
)

var pbRef=regexp.MustCompile(`^[A-Za-z0-9._:-]{1,192}$`)
var pbDestination=regexp.MustCompile(`^[A-Za-z0-9._:-]{1,256}$`)

type PBSelection struct {
 Sources []string `json:"sources"`
 Topics []string `json:"topics"`
 Events []string `json:"events"`
 MinimumSeverity Severity `json:"minimum_severity"`
 Channels []Channel `json:"channels"`
 Active bool `json:"active"`
 Muted bool `json:"muted"`
 OperationalConsent bool `json:"operational_consent"`
 PromotionalConsent bool `json:"promotional_consent"`
 Destinations map[Channel]string `json:"destinations"`
}
type PBConsentGrant struct {
 Issuer string `json:"issuer"`
 Recipient string `json:"recipient_ref"`
 SubscriptionID string `json:"subscription_id"`
 Revision uint64 `json:"revision"`
 Issued int64 `json:"issued_at_epoch"`
 Expires int64 `json:"expires_at_epoch"`
 Revoked bool `json:"revoked"`
 Selection PBSelection `json:"selection"`
}
type PBSignedConsent struct {
 Grant PBConsentGrant `json:"grant"`
 Signature string `json:"signature"`
}
type PBSubscriptionOwner struct {
 mu sync.Mutex
 issuer string
 key ed25519.PublicKey
 clock func() time.Time
 file *ownerstate.File
 rows map[string]PBSignedConsent
 store *Store
 events *ownerstate.File
 notices map[string]PBNotice
 failed bool
}

func PBConsentSigningBytes(g PBConsentGrant) []byte {
 raw,_:=json.Marshal(g)
 return append([]byte("420Notifications/PuffBuddies/recipient-consent/v1\n"),raw...)
}
func pbCanonical(g PBConsentGrant) Subscription {
 x:=g.Selection
 return Subscription{ID:g.SubscriptionID,Filters:Filters{Sources:x.Sources,Topics:x.Topics,Events:x.Events},
 MinimumSeverity:x.MinimumSeverity,Channels:x.Channels,Active:x.Active,Muted:x.Muted,
 OperationalConsent:x.OperationalConsent,PromotionalConsent:x.PromotionalConsent}
}
func pbAllowed(values []string,allowed map[string]bool)bool{
 seen:=map[string]bool{}
 for _,v:=range values{if !allowed[v]||seen[v]{return false};seen[v]=true}
 return true
}
func (o *PBSubscriptionOwner) valid(v PBSignedConsent)bool{
 g:=v.Grant;x:=g.Selection
 if g.Issuer!=o.issuer||!pbRef.MatchString(g.Recipient)||!pbRef.MatchString(g.SubscriptionID)||len(g.SubscriptionID)>160||
 g.Revision==0||g.Issued<0||g.Expires<=g.Issued||g.Expires-g.Issued>86400*30||x.PromotionalConsent||
 len(x.Sources)!=1||x.Sources[0]!="puffbuddies"||
 !pbAllowed(x.Topics,map[string]bool{"relationships":true,"messages":true,"account":true,"safety":true})||
 !pbAllowed(x.Events,map[string]bool{"matched":true,"message_available":true,"account_update":true,"eligibility_update":true,"safety_update":true})||
 len(x.Destinations)!=len(x.Channels){return false}
 for _,ch:=range x.Channels{if !pbDestination.MatchString(x.Destinations[ch]){return false}}
 // Revocation preserves a signed tombstone but never authorizes a delivery.
 if !g.Revoked&&pbCanonical(g).Validate()!=nil{return false}
 if g.Revoked&&(x.OperationalConsent||x.Active){return false}
 sig,e:=base64.RawURLEncoding.Strict().DecodeString(v.Signature)
 return e==nil&&len(sig)==ed25519.SignatureSize&&ed25519.Verify(o.key,PBConsentSigningBytes(g),sig)
}
func (o *PBSubscriptionOwner) rebuild(rows map[string]PBSignedConsent)(*Store,error){
 s:=NewStore()
 for id,v:=range rows{
  if id!=v.Grant.SubscriptionID||!o.valid(v){return nil,errors.New("invalid Notifications owner state")}
  if !v.Grant.Revoked{if _,e:=s.Create(pbCanonical(v.Grant));e!=nil{return nil,e}}
 }
 return s,nil
}
func NewPBSubscriptionOwner(issuer string,key ed25519.PublicKey,dir string,clock func()time.Time)(*PBSubscriptionOwner,error){
 if !pbRef.MatchString(issuer)||len(key)!=ed25519.PublicKeySize||clock==nil{return nil,errors.New("approved Notifications consent issuer required")}
 f,e:=ownerstate.Open(dir,"notifications.json");if e!=nil{return nil,e}
 o:=&PBSubscriptionOwner{issuer:issuer,key:append(ed25519.PublicKey(nil),key...),clock:clock,file:f,rows:map[string]PBSignedConsent{}}
 if e=f.Read(&o.rows);e!=nil||o.rows==nil{f.Close();return nil,errors.New("Notifications owner state unavailable")}
 o.store,e=o.rebuild(o.rows);if e!=nil{f.Close();return nil,e}
 ef,e:=ownerstate.Open(dir,"notification-events.json");if e!=nil{f.Close();return nil,e}
 o.events=ef;o.notices=map[string]PBNotice{}
 if e=ef.Read(&o.notices);e!=nil||o.notices==nil||len(o.notices)>10000{ef.Close();f.Close();return nil,errors.New("Notifications event state unavailable")}
 for k,n:=range o.notices{if k!=n.EventID||!validNotice(n){ef.Close();f.Close();return nil,errors.New("invalid notification event state")}}
 return o,nil
}
func (o *PBSubscriptionOwner) Close()error{o.mu.Lock();defer o.mu.Unlock();o.failed=true;e:=o.events.Close();other:=o.file.Close();if e!=nil{return e};return other}
func (o *PBSubscriptionOwner) Admit(v PBSignedConsent)error{
 o.mu.Lock();defer o.mu.Unlock()
 if o.failed{return errors.New("Notifications owner unavailable")}
 g:=v.Grant;now:=o.clock().Unix()
 if !o.valid(v)||g.Issued>now||(!g.Revoked&&g.Expires<=now){return errors.New("invalid signed recipient consent")}
 old,exists:=o.rows[g.SubscriptionID]
 if exists&&(g.Recipient!=old.Grant.Recipient||g.Revision<=old.Grant.Revision||g.Issued<old.Grant.Issued){return errors.New("recipient ownership or revision mismatch")}
 if !exists&&len(o.rows)>=10000{return errors.New("Notifications owner capacity")}
 // Clone caller-owned mutable data before retaining its signed value.
 raw,e:=json.Marshal(v);if e!=nil{return e}
 var copy PBSignedConsent;if e=json.Unmarshal(raw,&copy);e!=nil{return e}
 next:=make(map[string]PBSignedConsent,len(o.rows)+1);for k,x:=range o.rows{next[k]=x};next[g.SubscriptionID]=copy
 store,e:=o.rebuild(next);if e!=nil{return e}
 if e=o.file.Write(next);e!=nil{o.failed=true;return errors.New("Notifications owner state unavailable")}
 o.rows=next;o.store=store;return nil
}
func (o *PBSubscriptionOwner) Selection(recipient,id string)(*PBSelection,error){
 o.mu.Lock();defer o.mu.Unlock()
 if o.failed{return nil,errors.New("Notifications owner unavailable")}
 v,ok:=o.rows[id];now:=o.clock().Unix()
 if !ok||v.Grant.Recipient!=recipient||v.Grant.Revoked||v.Grant.Issued>now||v.Grant.Expires<=now{return nil,nil}
 if !o.valid(v){return nil,errors.New("Notifications owner signature unavailable")}
 sub,e:=o.store.Get(id);if e!=nil{return nil,e}
 d:=map[Channel]string{};for k,v:=range v.Grant.Selection.Destinations{d[k]=v}
 // Canonical Store owns the selection; no independent app copy of consent.
 return &PBSelection{Sources:append([]string{},sub.Filters.Sources...),Topics:append([]string{},sub.Filters.Topics...),
 Events:append([]string{},sub.Filters.Events...),MinimumSeverity:sub.MinimumSeverity,Channels:append([]Channel{},sub.Channels...),
 Active:sub.Active,Muted:sub.Muted,OperationalConsent:sub.OperationalConsent,PromotionalConsent:sub.PromotionalConsent,Destinations:d},nil
}
