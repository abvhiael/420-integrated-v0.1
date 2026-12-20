package account

import (
 "context"
 "crypto/sha256"
 "database/sql"
 "encoding/hex"
 "errors"
 "time"
)

// LIFTd gets only its own app subject and an opaque source-session binding.
// No global account, wallet, hardware identifier or grant is returned.
// The confidential digest lookup is not a bearer authentication endpoint.
type liftdSessionStatus struct {
 Active bool `json:"active"`
 App string `json:"app,omitempty"`
 Subject string `json:"subject,omitempty"`
 SessionID string `json:"sessionId,omitempty"`
 SourceBinding string `json:"sourceBinding,omitempty"`
 RecoveryEpoch int64 `json:"recoveryEpoch"`
 ExpiresAt int64 `json:"expiresAt,omitempty"`
}
func (s *SSOManager) liftdStatus(ctx context.Context,c ssoClient,raw string)(liftdSessionStatus,error){
 none:=liftdSessionStatus{}
 if c.app!="liftd"{return none,ErrAuthentication}
 digest,e:=hex.DecodeString(raw)
 if e!=nil||len(digest)!=32||hex.EncodeToString(digest)!=raw{return none,ErrInvalid}
 tx,e:=s.source.auth.store.db.BeginTx(ctx,nil);if e!=nil{return none,e};defer tx.Rollback()
 var subject,child,parent string;var revision int64;var expires time.Time
 e=tx.QueryRowContext(ctx,`SELECT p.subject_id,t.id,parent.id,a.revision,
 LEAST(t.expires_at,t.idle_until,parent.expires_at,parent.idle_until)
 FROM account420.sessions t
 JOIN account420.sessions parent ON parent.id=t.sso_source_id
 JOIN account420.accounts a ON a.id=t.account_id AND a.id=parent.account_id
 JOIN account420.app_subjects p ON p.account_id=t.account_id AND p.app_id=t.app_id
 WHERE t.token_digest=$1 AND t.app_id=$2 AND t.rp_id=$3
 AND t.method='sso' AND t.revoked_at IS NULL AND t.idle_until>clock_timestamp()
 AND t.expires_at>clock_timestamp() AND a.status='active'
 AND a.revision=t.account_revision AND a.revision=parent.account_revision
 AND parent.app_id=$4 AND parent.rp_id=$3 AND parent.method IN ('email','passkey')
 AND parent.revoked_at IS NULL AND parent.idle_until>clock_timestamp()
 AND parent.expires_at>clock_timestamp()
 FOR SHARE OF a,parent,t`,digest,c.app,s.source.auth.rp,s.source.app).Scan(&subject,&child,&parent,&revision,&expires)
 if errors.Is(e,sql.ErrNoRows){return none,nil}
 if e!=nil{return none,e}
 if !expires.After(time.Now()){return none,nil}
 binding:=sha256.Sum256([]byte("420/liftd/source-session/v1\x00"+subject+"\x00"+parent))
 if e=tx.Commit();e!=nil{return none,e}
 return liftdSessionStatus{Active:true,App:c.app,Subject:subject,SessionID:child,
 SourceBinding:hex.EncodeToString(binding[:]),RecoveryEpoch:revision,ExpiresAt:expires.Unix()},nil
}
