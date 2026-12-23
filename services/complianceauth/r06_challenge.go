package complianceauth
import("context";"time")

// Migration ten: do not rewrite historical migration checksums. Hash-only,
// tenant-scoped reservations are insert-only and quota-accounted. A challenge
// is burned even if signing subsequently fails. Operators must provision a
// retention/epoch strategy before sustained production issuance; never prune
// a live namespace and permit the same challenge to authorize again.
const r06ChallengeSQL = `
CREATE TABLE public.compliance_receipt_challenges (
 scope TEXT NOT NULL, challenge_digest TEXT NOT NULL CHECK(challenge_digest ~ '^[0-9a-f]{64}$'),
 request_digest TEXT NOT NULL CHECK(request_digest ~ '^[0-9a-f]{64}$'),
 kind TEXT NOT NULL CHECK(kind IN ('DOOBR','REGIONAL')),
 created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(scope,challenge_digest)
);
ALTER TABLE public.compliance_receipt_challenges ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.compliance_receipt_challenges FORCE ROW LEVEL SECURITY;
CREATE POLICY r06_bound_scope ON public.compliance_receipt_challenges
 USING(EXISTS(SELECT 1 FROM public.compliance_database_bindings b WHERE b.role_name=current_user AND b.publication_scope=compliance_receipt_challenges.scope))
 WITH CHECK(EXISTS(SELECT 1 FROM public.compliance_database_bindings b WHERE b.role_name=current_user AND b.publication_scope=compliance_receipt_challenges.scope));
CREATE TRIGGER r06_quota AFTER INSERT ON public.compliance_receipt_challenges FOR EACH ROW EXECUTE FUNCTION public.c072_bound_row();
`
type R06ChallengeStore interface{ReserveChallenge(context.Context,string,string,string,string)error}
func(s *C072Store)ReserveChallenge(ctx context.Context,tenant,kind,challenge,binding string)error{
 if s==nil||tenant!=s.Scope.Tenant||!c051Scope(tenant)||(kind!="DOOBR"&&kind!="REGIONAL")||!digestValid(challenge)||challenge==Digest(nil)||challenge=="0000000000000000000000000000000000000000000000000000000000000000"||!digestValid(binding){return ErrUnauthorized}
 tx,e:=s.begin(ctx);if e!=nil{return e};defer tx.Rollback()
 r,e:=tx.ExecContext(ctx,"INSERT INTO public.compliance_receipt_challenges(scope,challenge_digest,request_digest,kind) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING",s.PublicationScope,Digest([]byte(tenant+"\x00"+challenge)),binding,kind)
 if e!=nil{return ErrUnauthorized};n,e:=r.RowsAffected();if e!=nil||n!=1||ctx.Err()!=nil||s.commit(ctx,tx)!=nil{return ErrUnauthorized};return nil
}
func r06ReceiptExpiry(ctx context.Context,expiry time.Time)time.Time{
 if x:=r06GrantExpiry(ctx);!x.IsZero()&&x.Before(expiry){expiry=x};return time.Unix(expiry.Unix(),0).UTC()
}
