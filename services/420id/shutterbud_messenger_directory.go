package account
import("context";"crypto/hmac";"crypto/sha256";"encoding/base64";"errors";"io";"net/http";"strings";"time";"github.com/lib/pq")
// A distinct service identity may resolve only one or two ShutterBud-scoped
// current contract-wallet participants. No browser cookies, tokens, account
// IDs or signing authority are accepted or returned.
func(h *AcceptanceHandler) shutterBudMessengerDirectory(w http.ResponseWriter,r *http.Request){
 if r.Method!="POST"||r.URL.RawQuery!=""||r.Header.Get("Origin")!=""||r.Header.Get("Cookie")!=""||r.Header.Get("Sec-Fetch-Site")!=""||r.Header.Get("Content-Type")!="application/json"||r.Header.Get("Content-Encoding")!=""||len(r.Header.Values("Authorization"))!=1{deny(w,403);return}
 authorization:=r.Header.Get("Authorization");if len(authorization)>128{deny(w,403);return}
 ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second);defer cancel()
 digest:=sha256.Sum256([]byte(authorization))
 if e:=h.limit(ctx,digest[:],r.RemoteAddr,false);e!=nil{if errors.Is(e,errLimited){deny(w,429)}else{deny(w,503)};return}
 key,e:=base64.RawURLEncoding.Strict().DecodeString(strings.TrimPrefix(authorization,"Bearer "))
 if !strings.HasPrefix(authorization,"Bearer ")||e!=nil||len(key)!=32||len(h.shutterBudMessengerDirectoryKey)!=32||!hmac.Equal(key,h.shutterBudMessengerDirectoryKey){deny(w,403);return}
 raw,e:=io.ReadAll(http.MaxBytesReader(w,r.Body,2048));if e!=nil||!uniqueObject(raw){deny(w,400);return}
 var q struct{Subjects []string;ChainID int64}
 if !decodeRequest(raw,&q)||q.ChainID!=h.shutterBudMessengerDirectoryChain||len(q.Subjects)<1||len(q.Subjects)>2{deny(w,400);return}
 seen:=map[string]bool{};for _,s:=range q.Subjects{if !sb17Subject.MatchString(s)||seen[s]{deny(w,400);return};seen[s]=true}
 rows,e:=h.auth.store.db.QueryContext(ctx,"SELECT s.subject_id::text,w.wallet_address,w.kind FROM account420.app_subjects s JOIN account420.accounts a ON a.id=s.account_id JOIN account420.wallet_links w ON w.account_id=a.id WHERE s.app_id='shutterbud' AND s.subject_id=ANY($1::uuid[]) AND a.status='active' AND w.unlinked_at IS NULL AND w.chain_id=$2 LIMIT 5",pq.Array(q.Subjects),q.ChainID)
 if e!=nil{deny(w,503);return};defer rows.Close()
 wallets:=map[string]string{};used:=map[string]bool{}
 for rows.Next(){var subject,wallet,kind string;if e=rows.Scan(&subject,&wallet,&kind);e!=nil{deny(w,503);return};canonical,e:=canonicalWalletAddress(wallet);if !seen[subject]||wallets[subject]!=""||used[wallet]||kind!="contract"||e!=nil||canonical!=wallet{deny(w,403);return};wallets[subject]=wallet;used[wallet]=true}
 if rows.Err()!=nil{deny(w,503);return};if len(wallets)!=len(seen){deny(w,403);return}
 reply(w,200,map[string]any{"schema":"shutterbud-messenger-directory/v1","chainId":q.ChainID,"participants":wallets})
}
