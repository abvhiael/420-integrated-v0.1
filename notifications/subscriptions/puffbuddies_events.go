package subscriptions

import (
 "errors"
 "regexp"
 "sort"
)

// PBNotice is private owner state. No peer, message, conversation, wallet,
// report, device token or dating details cross this delivery boundary.
type PBNotice struct {
 EventID string `json:"event_id"`
 Recipient string `json:"recipient_ref"`
 Kind string `json:"kind"`
 Created int64 `json:"created"`
 Expires int64 `json:"expires"`
 Subscription string `json:"subscription"`
 Revision uint64 `json:"revision"`
 Read bool `json:"read"`
 Cancelled bool `json:"cancelled"`
}
type PBNoticeView struct {
 EventID string `json:"event_id"`
 Read bool `json:"read"`
}
var pbEventID=regexp.MustCompile("^[0-9a-f]{64}$")
var pbRecipient=regexp.MustCompile("^pb-[0-9a-f]{48}$")
var pbTopics=map[string]string{"matched":"relationships","message_available":"messages","account_update":"account","eligibility_update":"account","safety_update":"safety"}
func validNotice(n PBNotice)bool{return pbEventID.MatchString(n.EventID)&&pbRecipient.MatchString(n.Recipient)&&pbTopics[n.Kind]!=""&&n.Created>0&&n.Expires>n.Created&&n.Expires-n.Created<=7*86400&&pbRef.MatchString(n.Subscription)&&n.Revision>0}
func containsPB(xs []string,x string)bool{if len(xs)==0{return true};for _,v:=range xs{if v==x{return true}};return false}
func (o *PBSubscriptionOwner) eligibleNotice(g PBConsentGrant,kind string,now int64)bool{
 if g.Revoked||g.Issued>now||g.Expires<=now{return false}
 x:=g.Selection
 if !x.Active||x.Muted||!x.OperationalConsent||x.PromotionalConsent||x.MinimumSeverity>SeverityInfo||!containsPB(x.Topics,pbTopics[kind])||!containsPB(x.Events,kind){return false}
 for _,ch:=range x.Channels{if ch==ChannelInApp||ch==ChannelWeb{return true}}
 return false
}
func(o *PBSubscriptionOwner) currentNotice(n PBNotice,now int64)bool{
 g,ok:=o.rows[n.Subscription];return ok&&!n.Cancelled&&n.Expires>now&&g.Grant.Recipient==n.Recipient&&g.Grant.Revision==n.Revision&&o.valid(g)&&o.eligibleNotice(g.Grant,n.Kind,now)
}
func(o *PBSubscriptionOwner) pruneNotices(now int64)map[string]PBNotice{
 next:=map[string]PBNotice{}
 for k,v:=range o.notices{if v.Expires>now{next[k]=v}}
 return next
}
func(o *PBSubscriptionOwner) saveNotices(next map[string]PBNotice)error{
 if e:=o.events.Write(next);e!=nil{o.failed=true;return errors.New("notification owner state unavailable")}
 o.notices=next;return nil
}
// AdmitNotice is an actual durable in-app delivery, not an external push receipt.
// Current signed recipient consent is authoritative; no subscription ID is supplied by the app.
func(o *PBSubscriptionOwner) AdmitNotice(recipient,event,kind string,created,expires int64)(string,error){
 o.mu.Lock();defer o.mu.Unlock()
 if o.failed{return "",errors.New("owner unavailable")}
 now:=o.clock().Unix()
 if !pbRecipient.MatchString(recipient)||!pbEventID.MatchString(event)||pbTopics[kind]==""||created<=0||created>now||expires<=created||expires-created>7*86400{return "",errors.New("invalid event")}
 if expires<=now{return "suppressed",nil}
 if old,ok:=o.notices[event];ok{
  if old.Recipient!=recipient||old.Kind!=kind||old.Created!=created||old.Expires!=expires{return "",errors.New("event conflict")}
  if !o.currentNotice(old,now){return "suppressed",nil}
  return "delivered",nil
 }
 ids:=[]string{}
 for id,v:=range o.rows{if v.Grant.Recipient==recipient&&o.valid(v)&&o.eligibleNotice(v.Grant,kind,now){ids=append(ids,id)}}
 if len(ids)==0{return "suppressed",nil}
 sort.Strings(ids)
 next:=o.pruneNotices(now)
 if len(next)>=10000{return "",errors.New("notice capacity")}
 g:=o.rows[ids[0]].Grant
 next[event]=PBNotice{EventID:event,Recipient:recipient,Kind:kind,Created:created,Expires:expires,Subscription:g.SubscriptionID,Revision:g.Revision}
 if e:=o.saveNotices(next);e!=nil{return "",e}
 return "delivered",nil
}
func(o *PBSubscriptionOwner) NoticeFeed(recipient string)([]PBNoticeView,error){
 o.mu.Lock();defer o.mu.Unlock()
 if o.failed||!pbRecipient.MatchString(recipient){return nil,errors.New("owner unavailable")}
 now:=o.clock().Unix();next:=o.pruneNotices(now)
 if len(next)!=len(o.notices){if e:=o.saveNotices(next);e!=nil{return nil,e}}
 rows:=[]PBNotice{}
 for _,n:=range next{if n.Recipient==recipient&&o.currentNotice(n,now){rows=append(rows,n)}}
 sort.Slice(rows,func(i,j int)bool{if rows[i].Created==rows[j].Created{return rows[i].EventID<rows[j].EventID};return rows[i].Created>rows[j].Created})
 out:=[]PBNoticeView{};for _,n:=range rows{if len(out)>=100{break};out=append(out,PBNoticeView{n.EventID,n.Read})}
 return out,nil
}
func(o *PBSubscriptionOwner) ReadNotice(recipient,event string) (bool,error){
 o.mu.Lock();defer o.mu.Unlock()
 if o.failed{return false,errors.New("owner unavailable")}
 n,ok:=o.notices[event];if !ok||n.Recipient!=recipient||!o.currentNotice(n,o.clock().Unix()){return false,nil}
 if n.Read{return true,nil}
 next:=o.pruneNotices(o.clock().Unix());n.Read=true;next[event]=n
 if e:=o.saveNotices(next);e!=nil{return false,e};return true,nil
}

func(o *PBSubscriptionOwner) CancelNotice(recipient,event string)error{
 o.mu.Lock();defer o.mu.Unlock()
 if o.failed||!pbRecipient.MatchString(recipient)||!pbEventID.MatchString(event){return errors.New("owner unavailable")}
 n,ok:=o.notices[event];if !ok{return nil};if n.Recipient!=recipient{return errors.New("recipient mismatch")};if n.Cancelled{return nil}
 next:=o.pruneNotices(o.clock().Unix());if _,ok:=next[event];ok{n.Cancelled=true;next[event]=n}
 return o.saveNotices(next)
}
