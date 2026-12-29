// Package hzprojection implements the durable, non-authoritative HZ projection boundary.
package hzprojection

import (
 "bytes"
 "context"
 "crypto/aes"
 "crypto/cipher"
 "crypto/ed25519"
 "crypto/rand"
 "crypto/sha256"
 "crypto/subtle"
 "crypto/x509"
 "database/sql"
 "encoding/base64"
 "encoding/json"
 "encoding/pem"
 "errors"
 "fmt"
 "io"
 "net/http"
 "net/url"
 "regexp"
 "strconv"
 "strings"
 "time"

 _ "github.com/lib/pq"
)

const maxBody = 12 << 20
var hashRE=regexp.MustCompile("^(0x)?[0-9a-f]{64}$")
var refRE=regexp.MustCompile("^[A-Za-z0-9._:-]{1,128}$")
var secretRE=regexp.MustCompile("^[A-Za-z0-9_-]{43,128}$")
var errUnavailable=errors.New("HZ projection unavailable")
type Checkpoint struct { Height uint64 `json:"height"`; Hash string `json:"hash"`; AsOf int64 `json:"asOf"` }
type Envelope struct { Payload string `json:"payload"`; Signature string `json:"signature"` }
type Snapshot struct {
 SchemaVersion int `json:"schemaVersion"`
 Role string `json:"role"`
 ChainID uint64 `json:"chainId"`
 NetworkID string `json:"networkId"`
 ServiceID string `json:"serviceId"`
 Checkpoint Checkpoint `json:"checkpoint"`
 Sequence string `json:"sequence"`
 Commitment string `json:"snapshotCommitment"`
 CanonicalAuthority bool `json:"canonicalAuthority"`
 IssuedAt int64 `json:"issuedAt"`
 ExpiresAt int64 `json:"expiresAt"`
 Data json.RawMessage `json:"data"`
}
type Config struct { Role, NetworkID, ServiceID, Credential, ReadCredential string; ChainID uint64; Key ed25519.PublicKey }
func ConfigFromEnv(role string,chain uint64,get func(string)string)(Config,error){
 c:=Config{Role:role,ChainID:chain,NetworkID:get("HZ_PROJECTION_NETWORK_ID"),ServiceID:get("HZ_PROJECTION_SERVICE_ID"),Credential:get("HZ_PROJECTION_INGEST_CREDENTIAL"),ReadCredential:get("HZ_PROJECTION_READ_CREDENTIAL")}
 block,rest:=pem.Decode([]byte(get("HZ_PROJECTION_PUBLIC_KEY_PEM")));if block==nil||len(bytes.TrimSpace(rest))!=0{return c,errUnavailable}
 pub,e:=x509.ParsePKIXPublicKey(block.Bytes);if e!=nil{return c,e};var ok bool;c.Key,ok=pub.(ed25519.PublicKey)
 if !ok||!refRE.MatchString(c.NetworkID)||!refRE.MatchString(c.ServiceID)||chain==0||(role!="public"&&role!="notifications"){return c,errUnavailable};return c,nil
}
func decode(raw []byte,v any)error{d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields();if e:=d.Decode(v);e!=nil{return e};if e:=d.Decode(new(any));e!=io.EOF{return errUnavailable};return nil}
func (c Config) Verify(e Envelope,now time.Time)(Snapshot,error){
 var s Snapshot
 raw,er:=base64.RawURLEncoding.DecodeString(e.Payload);if er!=nil||len(raw)>8<<20{return s,errUnavailable}
 sig,er:=base64.RawURLEncoding.DecodeString(e.Signature);if er!=nil||len(c.Key)!=ed25519.PublicKeySize||!ed25519.Verify(c.Key,raw,sig){return s,errUnavailable}
 if decode(raw,&s)!=nil{return s,errUnavailable}
 seq,er:=strconv.ParseUint(s.Sequence,10,63)
 n:=now.UnixMilli()
 if er!=nil||seq==0||strconv.FormatUint(seq,10)!=s.Sequence||s.SchemaVersion!=1||s.Role!=c.Role||s.ChainID!=c.ChainID||s.NetworkID!=c.NetworkID||s.ServiceID!=c.ServiceID||s.CanonicalAuthority||s.Checkpoint.Height>9007199254740991||s.Checkpoint.AsOf<0||!strings.HasPrefix(s.Checkpoint.Hash,"0x")||!hashRE.MatchString(s.Checkpoint.Hash)||!hashRE.MatchString(s.Commitment)||len(s.Commitment)!=64||s.IssuedAt>n+5000||s.ExpiresAt<=n||s.ExpiresAt-s.IssuedAt!=60000{return s,errUnavailable}
 if _,er=rows(s);er!=nil{return s,er};return s,nil
}
type Public struct{
 Catalog []json.RawMessage `json:"catalog"`
 Search []json.RawMessage `json:"search"`
 Explorer []json.RawMessage `json:"explorer"`
 Activities []json.RawMessage `json:"activities"`
 Analytics json.RawMessage `json:"analytics"`
}
type notice struct{ID,Type,ObjectID,Account string;At int64;RelatedID *string}
type projectedRow struct{view,id string; data json.RawMessage}
func rows(s Snapshot)([]projectedRow,error){
 var out []projectedRow
 if s.Role=="notifications"{
  var ns []notice;if decode(s.Data,&ns)!=nil||ns==nil||len(ns)>100000{return nil,errUnavailable}
  seen:=map[string]bool{}
  for _,n:=range ns{
   if len(n.ID)!=64||!hashRE.MatchString(n.ID)||seen[n.ID]||!refRE.MatchString(n.Account)||!refRE.MatchString(n.ObjectID)||!refRE.MatchString(n.Type)||n.At<0||(n.RelatedID!=nil&&!refRE.MatchString(*n.RelatedID)){return nil,errUnavailable};seen[n.ID]=true
  };return out,nil
 }
 var p Public;if decode(s.Data,&p)!=nil||p.Catalog==nil||p.Search==nil||p.Explorer==nil||p.Activities==nil||!json.Valid(p.Analytics){return nil,errUnavailable}
 for _,group:=range []struct{view string;items []json.RawMessage}{{"catalog",p.Catalog},{"search",p.Search},{"explorer",p.Explorer},{"activities",p.Activities}}{
  seen:=map[string]bool{}
  for _,v:=range group.items{
   var id struct{ID,Kind string};if json.Unmarshal(v,&id)!=nil||!refRE.MatchString(id.ID)||!refRE.MatchString(id.Kind){return nil,errUnavailable}
   k:=id.Kind+":"+id.ID;if seen[k]{return nil,errUnavailable};seen[k]=true
   out=append(out,projectedRow{group.view,k,v})
  }
 }
 if len(out)>200000{return nil,errUnavailable};out=append(out,projectedRow{"analytics","aggregate",p.Analytics});return out,nil
}
type VerifyCheckpoint func(context.Context,Checkpoint)error
type Store struct{db *sql.DB; cfg Config; aead cipher.AEAD; namespace string}
func Open(ctx context.Context,dsn string,c Config,key []byte)(*Store,error){
 if dsn==""||!secretRE.MatchString(c.Credential)||!secretRE.MatchString(c.ReadCredential)||c.Credential==c.ReadCredential||len(key)!=32{return nil,errUnavailable}
 block,e:=aes.NewCipher(key);if e!=nil{return nil,e};aead,e:=cipher.NewGCM(block);if e!=nil{return nil,e}
 db,e:=sql.Open("postgres",dsn);if e!=nil{return nil,e};db.SetMaxOpenConns(8)
 _,e=db.ExecContext(ctx,`CREATE TABLE IF NOT EXISTS hz_cross_service_head(namespace text PRIMARY KEY,sequence bigint NOT NULL,commitment text NOT NULL,material_hash text NOT NULL,body bytea NOT NULL);
 CREATE TABLE IF NOT EXISTS hz_cross_service_rows(namespace text NOT NULL REFERENCES hz_cross_service_head(namespace) ON DELETE CASCADE,view text NOT NULL,object_id text NOT NULL,data jsonb NOT NULL,PRIMARY KEY(namespace,view,object_id));`)
 if e!=nil{db.Close();return nil,e}
 return &Store{db,c,aead,fmt.Sprintf("%d:%s:%s:%s",c.ChainID,c.NetworkID,c.ServiceID,c.Role)},nil
}
func(s *Store)Close()error{return s.db.Close()}
func(s *Store) seal(e Envelope)([]byte,error){b,er:=json.Marshal(e);if er!=nil{return nil,er};n:=make([]byte,s.aead.NonceSize());if _,er=rand.Read(n);er!=nil{return nil,er};return s.aead.Seal(n,n,b,[]byte(s.namespace)),nil}
func(s *Store) unseal(b []byte)(Envelope,error){var e Envelope;n:=s.aead.NonceSize();if len(b)<n{return e,errUnavailable};raw,er:=s.aead.Open(nil,b[:n],b[n:],[]byte(s.namespace));if er!=nil{return e,er};er=decode(raw,&e);return e,er}
func(s *Store) Apply(ctx context.Context,e Envelope,v VerifyCheckpoint)(Snapshot,error){
 p,er:=s.cfg.Verify(e,time.Now());if er!=nil{return p,er};if er=v(ctx,p.Checkpoint);er!=nil{return p,er}
 items,er:=rows(p);if er!=nil{return p,er};sealed,er:=s.seal(e);if er!=nil{return p,er}
 // Bind exact stable signed content, excluding only delivery timestamps.
 h:=sha256.Sum256(append([]byte(fmt.Sprintf("%d:%s:%d:",p.Checkpoint.Height,p.Checkpoint.Hash,p.Checkpoint.AsOf)),p.Data...));material:=fmt.Sprintf("%x",h)
 tx,er:=s.db.BeginTx(ctx,nil);if er!=nil{return p,er};defer tx.Rollback()
 if _,er=tx.ExecContext(ctx,"SELECT pg_advisory_xact_lock(hashtext($1))",s.namespace);er!=nil{return p,er}
 var old int64;var commitment,oldMaterial string
 er=tx.QueryRowContext(ctx,"SELECT sequence,commitment,material_hash FROM hz_cross_service_head WHERE namespace=$1 FOR UPDATE",s.namespace).Scan(&old,&commitment,&oldMaterial)
 if er!=nil&&!errors.Is(er,sql.ErrNoRows){return p,er}
 seq,_:=strconv.ParseInt(p.Sequence,10,64)
 if seq<old||seq==old&&(commitment!=p.Commitment||oldMaterial!=material){return p,errUnavailable}
 if _,er=tx.ExecContext(ctx,`INSERT INTO hz_cross_service_head(namespace,sequence,commitment,material_hash,body)VALUES($1,$2,$3,$4,$5) ON CONFLICT(namespace)DO UPDATE SET sequence=excluded.sequence,commitment=excluded.commitment,material_hash=excluded.material_hash,body=excluded.body`,s.namespace,seq,p.Commitment,material,sealed);er!=nil{return p,er}
 if seq>old{
  if _,er=tx.ExecContext(ctx,"DELETE FROM hz_cross_service_rows WHERE namespace=$1",s.namespace);er!=nil{return p,er}
  for _,item:=range items{if _,er=tx.ExecContext(ctx,"INSERT INTO hz_cross_service_rows(namespace,view,object_id,data)VALUES($1,$2,$3,$4::jsonb)",s.namespace,item.view,item.id,string(item.data));er!=nil{return p,er}}
 }
 if er=v(ctx,p.Checkpoint);er!=nil{return p,er};return p,tx.Commit()
}
func(s *Store) Current(ctx context.Context)(Envelope,error){var b []byte;er:=s.db.QueryRowContext(ctx,"SELECT body FROM hz_cross_service_head WHERE namespace=$1",s.namespace).Scan(&b);if er!=nil{return Envelope{},er};return s.unseal(b)}
func authorized(r *http.Request,secret string)bool{a:=sha256.Sum256([]byte(r.Header.Get("Authorization")));b:=sha256.Sum256([]byte("Bearer "+secret));return secretRE.MatchString(secret)&&r.Header.Get("Origin")==""&&r.Header.Get("Cookie")==""&&subtle.ConstantTimeCompare(a[:],b[:])==1}
func write(w http.ResponseWriter,status int,v any){w.Header().Set("Content-Type","application/json");w.Header().Set("Cache-Control","no-store");w.WriteHeader(status);_ =json.NewEncoder(w).Encode(v)}
func unavailable(w http.ResponseWriter){write(w,503,map[string]string{"error":"HZ_PROJECTION_UNAVAILABLE"})}
// Read SQL rows in one snapshot and compare against the signed source envelope.
// A missing, extra or modified projection must not be served.
func(s *Store) verifyRows(ctx context.Context,p Snapshot)error{
 tx,e:=s.db.BeginTx(ctx,&sql.TxOptions{Isolation:sql.LevelRepeatableRead,ReadOnly:true});if e!=nil{return e};defer tx.Rollback()
 var seq int64;var commitment string
 if e=tx.QueryRowContext(ctx,"SELECT sequence,commitment FROM hz_cross_service_head WHERE namespace=$1",s.namespace).Scan(&seq,&commitment);e!=nil{return e}
 if strconv.FormatInt(seq,10)!=p.Sequence||commitment!=p.Commitment{return errUnavailable}
 expected,e:=rows(p);if e!=nil{return e}
 var count int
 if e=tx.QueryRowContext(ctx,"SELECT count(*) FROM hz_cross_service_rows WHERE namespace=$1",s.namespace).Scan(&count);e!=nil||count!=len(expected){return errUnavailable}
 for _,item:=range expected{var ok bool
  if e=tx.QueryRowContext(ctx,"SELECT data=$4::jsonb FROM hz_cross_service_rows WHERE namespace=$1 AND view=$2 AND object_id=$3",s.namespace,item.view,item.id,string(item.data)).Scan(&ok);e!=nil||!ok{return errUnavailable}
 }
 return tx.Commit()
}
func(s *Store) verifiedCurrent(ctx context.Context,v VerifyCheckpoint,sourceCurrent func(context.Context)(Envelope,error))(Envelope,Snapshot,error){
 e,er:=s.Current(ctx);if er!=nil{return Envelope{},Snapshot{},er}
 p,er:=s.cfg.Verify(e,time.Now());if er!=nil||v(ctx,p.Checkpoint)!=nil||sourceCurrent==nil{return Envelope{},Snapshot{},errUnavailable}
 fresh,er:=sourceCurrent(ctx);if er!=nil{return Envelope{},Snapshot{},er}
 f,er:=s.cfg.Verify(fresh,time.Now());if er!=nil||f.Sequence!=p.Sequence||f.Commitment!=p.Commitment||!bytes.Equal(f.Data,p.Data){return Envelope{},Snapshot{},errUnavailable}
 if er=s.verifyRows(ctx,f);er!=nil{return Envelope{},Snapshot{},er}
 return fresh,f,nil
}
func(s *Store) Handler(v VerifyCheckpoint,sourceCurrent func(context.Context)(Envelope,error))http.Handler{
 mux:=http.NewServeMux()
 mux.HandleFunc("POST /internal/420hz/projection",func(w http.ResponseWriter,r *http.Request){
  if !authorized(r,s.cfg.Credential){w.WriteHeader(403);return}
  raw,er:=io.ReadAll(http.MaxBytesReader(w,r.Body,maxBody));var e Envelope;if er!=nil||decode(raw,&e)!=nil{w.WriteHeader(400);return}
  p,er:=s.Apply(r.Context(),e,v);if er!=nil{unavailable(w);return};write(w,200,map[string]any{"role":p.Role,"sequence":p.Sequence,"snapshotCommitment":p.Commitment,"accepted":true})
 })
 if s.cfg.Role=="public"{mux.HandleFunc("GET /internal/420hz/projection/public",func(w http.ResponseWriter,r *http.Request){
  if !authorized(r,s.cfg.ReadCredential){w.WriteHeader(403);return}
  fresh,_,er:=s.verifiedCurrent(r.Context(),v,sourceCurrent);if er!=nil{unavailable(w);return};write(w,200,fresh)
 })}else{
  mux.HandleFunc("GET /internal/420hz/projection/inbox",func(w http.ResponseWriter,r *http.Request){
   if !authorized(r,s.cfg.ReadCredential){w.WriteHeader(403);return}
   account:=r.URL.Query().Get("account");if !refRE.MatchString(account)||len(r.URL.Query())!=1{w.WriteHeader(400);return}
   _,p,er:=s.verifiedCurrent(r.Context(),v,sourceCurrent);if er!=nil{unavailable(w);return}
   var raw []json.RawMessage;if json.Unmarshal(p.Data,&raw)!=nil{unavailable(w);return}
   out:=make([]json.RawMessage,0);for _,n:=range raw{var v notice;if json.Unmarshal(n,&v)!=nil{unavailable(w);return};if v.Account==account{out=append(out,n)}}
   write(w,200,map[string]any{"role":p.Role,"sequence":p.Sequence,"snapshotCommitment":p.Commitment,"data":out})
  })
 }
 return mux
}
func Fetch(origin,path,credential string)(func(context.Context)(Envelope,error),error){
 u,e:=url.Parse(origin);if e!=nil||u.Scheme!="https"||u.Host==""||u.User!=nil||u.RawQuery!=""||u.Fragment!=""||u.Path!=""||!secretRE.MatchString(credential){return nil,errUnavailable}
 return func(ctx context.Context)(Envelope,error){var v Envelope;er:=get(ctx,origin+path,credential,&v);return v,er},nil
}
func get(ctx context.Context,endpoint,credential string,out any)error{
 cl:=http.Client{Timeout:8*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 req,e:=http.NewRequestWithContext(ctx,"GET",endpoint,nil);if e!=nil{return e};if credential!=""{req.Header.Set("Authorization","Bearer "+credential)}
 res,e:=cl.Do(req);if e!=nil{return e};defer res.Body.Close();if res.StatusCode!=200{return errUnavailable}
 b,e:=io.ReadAll(io.LimitReader(res.Body,maxBody+1));if e!=nil||len(b)>maxBody{return errUnavailable};return json.Unmarshal(b,out)
}
func HTTPCheckpoint(origin string,chain uint64,genesis string) VerifyCheckpoint{
 return func(ctx context.Context,p Checkpoint)error{
  var health struct{CanonicalAuthority bool;Health struct{ChainID,FinalizedHeight uint64;State string}}
  type block struct{ChainID,Number uint64;Hash,Finality string}
  var g,b block
  if !hashRE.MatchString(genesis)||get(ctx,origin+"/v1/health","",&health)!=nil||health.CanonicalAuthority||health.Health.ChainID!=chain||health.Health.State!="HEALTHY"||health.Health.FinalizedHeight<p.Height||get(ctx,origin+"/v1/blocks/0","",&g)!=nil||g.ChainID!=chain||g.Number!=0||g.Hash!=genesis||get(ctx,origin+"/v1/blocks/"+strconv.FormatUint(p.Height,10),"",&b)!=nil||b.ChainID!=chain||b.Number!=p.Height||b.Hash!=p.Hash||b.Finality!="FINALIZED"{return errUnavailable};return nil
 }
}
type Response struct{SchemaVersion int `json:"schemaVersion"`;ChainID uint64 `json:"chainId"`;Checkpoint Checkpoint `json:"checkpoint"`;Sequence string `json:"sequence"`;Commitment string `json:"snapshotCommitment"`;CanonicalAuthority bool `json:"canonicalAuthority"`;Data json.RawMessage `json:"data"`}
func IndexerHandler(c Config,source func(context.Context)(Envelope,error),v VerifyCheckpoint)http.Handler{
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Method!="GET"{w.WriteHeader(405);return};if source==nil{unavailable(w);return}
  e,er:=source(r.Context());if er!=nil{unavailable(w);return};p,er:=c.Verify(e,time.Now());if er!=nil||v(r.Context(),p.Checkpoint)!=nil{unavailable(w);return}
  var views map[string]json.RawMessage;if json.Unmarshal(p.Data,&views)!=nil{unavailable(w);return};view:=strings.TrimPrefix(r.URL.Path,"/v1/420hz/")
  if view!="catalog"&&view!="search"&&view!="analytics"&&view!="explorer"&&view!="activities"{w.WriteHeader(404);return}
  data:=views[view];if len(data)==0{unavailable(w);return}
  write(w,200,Response{1,p.ChainID,p.Checkpoint,p.Sequence,p.Commitment,false,data})
 })
}
func ConsumerHandler(origin,view string,chain uint64)http.Handler{
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  if r.Method!="GET"{w.WriteHeader(405);return};var res Response
  if get(r.Context(),strings.TrimRight(origin,"/")+"/v1/420hz/"+view,"",&res)!=nil||res.SchemaVersion!=1||res.ChainID!=chain||res.CanonicalAuthority||!hashRE.MatchString(res.Checkpoint.Hash)||!hashRE.MatchString(res.Commitment)||!json.Valid(res.Data){unavailable(w);return}
  write(w,200,res)
 })
}
