package smokesignals

import (
 "bytes"
 "database/sql"
 "encoding/json"
 "errors"
 "io"
 "net/http"
 "net/url"
 "strconv"
 "strings"
 "unicode/utf8"

 gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
)
func signalError(w http.ResponseWriter,e error){
 switch{
 case errors.Is(e,ErrSignalInput):deny(w,400)
 case errors.Is(e,ErrSignalConflict):deny(w,409)
 case errors.Is(e,ErrSignalForbidden):deny(w,403)
 default:dbError(w,e)
 }
}
func strictSignal(r *http.Request,out *SignalCommand)bool{return strictRich(r,out)}
func strictRich(r *http.Request,out any)bool{
 if r.Header.Get("Content-Type")!="application/json"||r.Header.Get("Content-Encoding")!=""{return false}
 const max=320*1024
 b,e:=io.ReadAll(io.LimitReader(r.Body,max+1));if e!=nil||len(b)>max||!utf8.Valid(b){return false}
 d:=json.NewDecoder(bytes.NewReader(b));first,e:=d.Token();if e!=nil||first!=json.Delim('{'){return false}
 seen:=map[string]bool{}
 for d.More(){k,e:=d.Token();s,ok:=k.(string);if e!=nil||!ok{return false};s=strings.ToLower(s);if seen[s]{return false};seen[s]=true;var raw json.RawMessage;if d.Decode(&raw)!=nil{return false}}
 last,e:=d.Token();if e!=nil||last!=json.Delim('}')||d.Decode(new(any))!=io.EOF{return false}
 d=json.NewDecoder(bytes.NewReader(b));d.DisallowUnknownFields();return d.Decode(out)==nil&&d.Decode(new(any))==io.EOF
}
func signalPage(r *http.Request)(int,int,error){
 q,e:=url.ParseQuery(r.URL.RawQuery);if e!=nil{return 0,0,ErrSignalInput}
 for k,v:=range q{if (k!="limit"&&k!="offset")||len(v)!=1{return 0,0,ErrSignalInput}}
 limit,offset:=30,0
 if q.Has("limit"){limit,e=strconv.Atoi(q.Get("limit"));if e!=nil{return 0,0,ErrSignalInput}}
 if q.Has("offset"){offset,e=strconv.Atoi(q.Get("offset"));if e!=nil{return 0,0,ErrSignalInput}}
 if limit<1||limit>50||offset<0||offset>10000{return 0,0,ErrSignalInput};return limit,offset,nil
}
func (h *Handler) serveSignals(w http.ResponseWriter,r *http.Request,path string){
 ctx:=r.Context()
 viewer,e:=h.auth.Current(ctx,r)
 if errors.Is(e,gateway.ErrNotAuthenticated){viewer=""}else if e!=nil||!subjectRE.MatchString(viewer){deny(w,503);return}
 if r.Method=="POST"&&path=="signals/commands"{
  if viewer==""{deny(w,401);return};if r.URL.RawQuery!=""{deny(w,400);return}
  var c SignalCommand;if !strictSignal(r,&c){deny(w,400);return}
  s,e:=h.ApplySignal(ctx,viewer,c);if e!=nil{signalError(w,e);return};reply(w,200,s);return
 }
 if r.Method!="GET"{deny(w,405);return}
 if strings.HasPrefix(path,"signals/commands/"){if viewer==""{deny(w,401);return};id:=strings.TrimPrefix(path,"signals/commands/");if !uuidRE.MatchString(id)||r.URL.RawQuery!=""{deny(w,400);return};v,e:=h.mobileCommandReceipt(ctx,viewer,id);if e!=nil{signalError(w,e);return};reply(w,200,v);return}
 limit,offset,e:=signalPage(r);if e!=nil{signalError(w,e);return}
 switch path{
 case "me/signals":
  if viewer==""{deny(w,401);return}
  s,e:=h.listSignals(ctx,viewer,"mine","",limit,offset);if e!=nil{signalError(w,e);return};reply(w,200,s);return
 case "signals":
  s,e:=h.listSignals(ctx,viewer,"public","",limit,offset);if e!=nil{signalError(w,e);return};reply(w,200,s);return
 }
 p:=strings.Split(path,"/");if len(p)<2||len(p)>3||p[0]!="signals"||!uuidRE.MatchString(p[1]){deny(w,404);return}
 id:=p[1]
 if len(p)==2{
  if r.URL.RawQuery!=""{deny(w,400);return}
  s,e:=h.Signal(ctx,viewer,id);if e!=nil{signalError(w,e);return};reply(w,200,s);return
 }
 switch p[2]{
 case "replies":
  // A draft's owner may read it, but unpublished parent conversations are
  // never exposed. Require actual current ancestor visibility.
  var visible bool
  if e=h.db.QueryRowContext(ctx,"SELECT smoke_signals.can_view_published($1,$2)",id,viewer).Scan(&visible);e!=nil{signalError(w,e);return}
  if !visible{signalError(w,sql.ErrNoRows);return}
  s,e:=h.listSignals(ctx,viewer,"replies",id,limit,offset);if e!=nil{signalError(w,e);return};reply(w,200,s)
 case "history":
  if viewer==""{deny(w,401);return}
  s,e:=h.signalHistory(ctx,viewer,id,limit,offset);if e!=nil{signalError(w,e);return};reply(w,200,s)
 default:deny(w,404)
 }
}
