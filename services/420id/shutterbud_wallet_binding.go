package account
import(
 "context"
 "crypto/hmac"
 "crypto/sha256"
 "encoding/hex"
 "net/http"
 "regexp"
)
var sb17Subject=regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$")
// Only the confidential approved ShutterBud client can obtain current wallet
// bindings of its own scoped subjects. Never returns the account UUID.
func(h *AcceptanceHandler) shutterBudWalletBinding(ctx context.Context,w http.ResponseWriter,c ssoClient,raw []byte){
 if c.app!="shutterbud"||len(h.shutterBudEconomicsKey)!=32{deny(w,403);return}
 var in struct{Subject string;ChainID int64}
 if !decodeRequest(raw,&in)||!sb17Subject.MatchString(in.Subject)||in.ChainID!=h.shutterBudEconomicsChain{deny(w,400);return}
 rows,e:=h.auth.store.db.QueryContext(ctx,"SELECT w.wallet_address,w.kind,a.id::text FROM account420.app_subjects s JOIN account420.accounts a ON a.id=s.account_id JOIN account420.wallet_links w ON w.account_id=a.id WHERE s.app_id='shutterbud' AND s.subject_id=$1 AND a.status='active' AND w.unlinked_at IS NULL AND w.chain_id=$2 LIMIT 2",in.Subject,in.ChainID)
 if e!=nil{deny(w,503);return};defer rows.Close()
 var wallet,kind,account string;n:=0;for rows.Next(){if e=rows.Scan(&wallet,&kind,&account);e!=nil{deny(w,503);return};n++}
 if rows.Err()!=nil{deny(w,503);return}
 if n!=1||!sb17Subject.MatchString(account)||(kind!="eoa"&&kind!="contract"){deny(w,403);return}
 if v,e:=canonicalWalletAddress(wallet);e!=nil||v!=wallet{deny(w,403);return}
 m:=hmac.New(sha256.New,h.shutterBudEconomicsKey);m.Write([]byte("420/ATTENTION/SUBJECT/V1\x00"+account))
 reply(w,200,map[string]any{"schema":"shutterbud-wallet-binding/v1","subject":in.Subject,"chainId":in.ChainID,"wallet":wallet,"attentionSubject":"0x"+hex.EncodeToString(m.Sum(nil))})
}
