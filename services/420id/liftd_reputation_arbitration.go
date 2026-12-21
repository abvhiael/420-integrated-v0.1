package account

import (
 "context"
 "crypto/sha256"
 "crypto/subtle"
 "database/sql"
 "encoding/json"
 "io"
 "net/http"
)
type LiftdDisputeDirectory struct{db *sql.DB;reader IdentityNamesReader;chain int64;reputation,arbitration string}
// Separate managed credentials authorize only app-to-profile and app-to-wallet
// resolution. No user-supplied account or controller is accepted.
func NewLiftdDisputeDirectory(db *sql.DB,reader IdentityNamesReader,chain int64,reputation,arbitration string)(*LiftdDisputeDirectory,error){
 if db==nil||reader==nil||chain<1||len(reputation)<32||len(reputation)>256||len(arbitration)<32||len(arbitration)>256||reputation==arbitration{return nil,ErrInvalid};return &LiftdDisputeDirectory{db,reader,chain,reputation,arbitration},nil
}
func(d *LiftdDisputeDirectory) wallet(ctx context.Context,subject string)(string,error){
 var wallet string;e:=d.db.QueryRowContext(ctx,`SELECT w.wallet_address FROM account420.app_subjects s JOIN account420.accounts a ON a.id=s.account_id JOIN account420.wallet_links w ON w.account_id=a.id WHERE s.app_id='liftd' AND s.subject_id=$1 AND a.status='active' AND w.chain_id=$2 AND w.kind='contract' AND w.unlinked_at IS NULL`,subject,d.chain).Scan(&wallet);if e!=nil{return "",e};v,e:=canonicalWalletAddress(wallet);if e!=nil||v!=wallet{return "",ErrAuthentication};return wallet,nil
}
func(d *LiftdDisputeDirectory) profile(ctx context.Context,subject string)(string,error){
 var profile,wallet string
 e:=d.db.QueryRowContext(ctx,`SELECT n.identity_profile_id,n.wallet_address FROM account420.app_subjects s JOIN account420.accounts a ON a.id=s.account_id JOIN account420.identity_names_preferences n ON n.account_id=a.id JOIN account420.wallet_links w ON w.account_id=a.id AND w.wallet_address=n.wallet_address AND w.chain_id=n.chain_id WHERE s.app_id='liftd' AND s.subject_id=$1 AND a.status='active' AND n.chain_id=$2 AND w.unlinked_at IS NULL`,subject,d.chain).Scan(&profile,&wallet)
 if e!=nil{return "",e};v,e:=d.reader.Verify(ctx,d.chain,wallet,profile,"")
 if e!=nil||!v.IdentityActive||v.IdentityProfileID!=profile||v.WalletAddress!=wallet||v.ChainID!=d.chain||v.FinalizedBlockHash==""||v.VerifiedAt.IsZero(){return "",ErrAuthentication}
 // Recheck the durable opt-in and active account/link after the independent read.
 var current string;e=d.db.QueryRowContext(ctx,`SELECT n.identity_profile_id FROM account420.app_subjects s JOIN account420.accounts a ON a.id=s.account_id JOIN account420.identity_names_preferences n ON n.account_id=a.id JOIN account420.wallet_links w ON w.account_id=a.id AND w.wallet_address=n.wallet_address AND w.chain_id=n.chain_id WHERE s.app_id='liftd' AND s.subject_id=$1 AND a.status='active' AND n.chain_id=$2 AND n.wallet_address=$3 AND w.unlinked_at IS NULL`,subject,d.chain,wallet).Scan(&current)
 if e!=nil||current!=profile{return "",ErrAuthentication};return profile,nil
}
func(d *LiftdDisputeDirectory) ServeHTTP(w http.ResponseWriter,r *http.Request){
 w.Header().Set("Content-Type","application/json");w.Header().Set("Cache-Control","no-store")
 deny:=func(code int){w.WriteHeader(code);json.NewEncoder(w).Encode(map[string]string{"error":"authority_denied"})}
 profile:=r.URL.Path=="/v1/internal/reputation/liftd-profile";wallet:=r.URL.Path=="/v1/internal/arbitration/liftd-wallet"
 credential:=d.arbitration;if profile{credential=d.reputation}
 a:=sha256.Sum256([]byte(r.Header.Get("Authorization")));b:=sha256.Sum256([]byte("Bearer "+credential))
 if (!profile&&!wallet)||r.URL.RawQuery!=""||r.Header.Get("Origin")!=""||r.Header.Get("Cookie")!=""||subtle.ConstantTimeCompare(a[:],b[:])!=1{deny(403);return}
 if r.Method=="GET"&&wallet{json.NewEncoder(w).Encode(map[string]bool{"ready":true});return}
 if r.Method!="POST"||r.Header.Get("Content-Type")!="application/json"{deny(400);return}
 var in struct{App string `json:"app"`;Subject string `json:"subject"`;ChainID int64 `json:"chainId,omitempty"`;Nonce string `json:"nonce,omitempty"`}
 dec:=json.NewDecoder(http.MaxBytesReader(w,r.Body,2048));dec.DisallowUnknownFields()
 if dec.Decode(&in)!=nil||dec.Decode(&struct{}{})!=io.EOF||in.App!="liftd"||!validID(in.Subject){deny(400);return}
 if profile{
  if in.ChainID!=0||in.Nonce!=""{deny(400);return};p,e:=d.profile(r.Context(),in.Subject);if e!=nil{deny(403);return}
  json.NewEncoder(w).Encode(map[string]any{"App":"liftd","Subject":in.Subject,"Profile":map[string]string{"Type":"PROFILE","ID":p},"Active":true,"Verified":true});return
 }
 if in.ChainID!=d.chain||len(in.Nonce)!=32{deny(400);return};v,e:=d.wallet(r.Context(),in.Subject);if e!=nil{deny(403);return}
 json.NewEncoder(w).Encode(map[string]any{"app":"liftd","subject":in.Subject,"chainId":d.chain,"nonce":in.Nonce,"wallet":v,"active":true})
}
