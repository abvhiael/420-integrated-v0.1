package smokesignals

import "context"

// A lost response must be reconciled against the immutable command journal.
// Only the authenticated author can see an applied command's current receipt;
// neither private body text nor another user's publication ID is exported.
type MobileCommandReceipt struct{
 Applied bool `json:"applied"`
 ID string `json:"id"`
 State string `json:"state"`
 Audience string `json:"audience"`
 Revision int64 `json:"revision"`
}
func(h *Handler) mobileCommandReceipt(ctx context.Context,subject,command string)(MobileCommandReceipt,error){
 var v MobileCommandReceipt
 if !subjectRE.MatchString(subject)||!uuidRE.MatchString(command){return v,ErrSignalInput}
 e:=h.db.QueryRowContext(ctx,`SELECT p.id::text,p.state,p.audience,p.revision FROM smoke_signals.publication_commands c JOIN smoke_signals.publications p ON p.id=c.publication_id AND p.author=c.author JOIN smoke_signals.profiles a ON a.subject=p.author WHERE c.author=$1 AND c.command_id=$2 AND a.status='active'`,subject,command).Scan(&v.ID,&v.State,&v.Audience,&v.Revision)
 if e!=nil{return MobileCommandReceipt{},e};v.Applied=true;return v,nil
}
