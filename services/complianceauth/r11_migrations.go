package complianceauth

import (
 "context"
 "database/sql"
 "embed"
 "encoding/json"
 "os"
 "path/filepath"
)

// Legacy standalone SQL files remain immutable historical inputs. The actual
// transactional migration ledger uses the embedded Go SQL, not the legacy
// administrator wrappers. Never replace a committed migration checksum.
 //go:embed migrations/*.sql
var r11LegacySQL embed.FS

func c071MigrationScripts()[]string{
 return []string{PublicationSchemaSQL,C064AuthorSchemaSQL,C065ReviewSchemaSQL,C067AuditSchemaSQL,c071HardeningSQL,c072DurableSQL,c074CapacitySQL,c075PrivacySQL,C077TelemetrySQL,r06ChallengeSQL,r11RecoverySQL}
}
type r11Queryer interface{
 QueryContext(context.Context,string,...any)(*sql.Rows,error)
}
func r11VerifyMigrationPrefix(ctx context.Context,db r11Queryer,complete bool)error{
 rows,e:=db.QueryContext(ctx,"SELECT version,checksum FROM public.compliance_schema_migrations ORDER BY version");if e!=nil{return ErrC071Storage};defer rows.Close()
 scripts:=c071MigrationScripts();i:=0
 for rows.Next(){var v int;var checksum string;if rows.Scan(&v,&checksum)!=nil||i>=len(scripts)||v!=i+1||checksum!=Digest([]byte(scripts[i])){return ErrC071Storage};i++}
 if rows.Err()!=nil||complete&&i!=len(scripts){return ErrC071Storage};return nil
}
func r11MigrationInventory()([]byte,error){
 legacy:=map[string]string{}
 entries,e:=r11LegacySQL.ReadDir("migrations");if e!=nil{return nil,e}
 for _,f:=range entries{b,e:=r11LegacySQL.ReadFile("migrations/"+f.Name());if e!=nil{return nil,e};legacy[f.Name()]=Digest(b)}
 expected:=map[string]string{"0001_publication_fences.sql":"320ba6c334b4eb8f4c040ef528bd6331cb5c2426e3a3e854b2fc7b9d0ae6b509","0002_author_drafts.sql":"5172965d43df52b1558e14846258f7e90b37583a2e9d509785a3458e58a9db96","0003_independent_reviews.sql":"379b3b8bb92f8500feb37b3f634d7c4e71454232e76f2fecb8d6536f93250b12","0004_auditor_access.sql":"4780cad20ba3270a9c15ed4d8dc8b9b3996398aaa5b568cfce02a06a2d59b5e5"}
 if len(legacy)!=len(expected){return nil,ErrC071Storage};for f,h:=range expected{if legacy[f]!=h{return nil,ErrC071Storage}}
 names:=[]string{"publication","author","review","audit","protected-storage","durable-activation","capacity","privacy","telemetry","receipt-challenges","recovery"}
 type item struct{Version int;Name,Checksum string}
 var out []item;for i,s:=range c071MigrationScripts(){out=append(out,item{i+1,names[i],Digest([]byte(s))})}
 return json.MarshalIndent(struct{LegacyStandalone map[string]string;RuntimeLedger []item;ExternalRecoverySchemaSHA256 string}{legacy,out,Digest([]byte(C076ExternalAuthoritySQL))},"","  ")
}
func r11WriteMigrationInventory()error{
 out:=os.Getenv("COMP_R11_OUT");if out==""{return nil};b,e:=r11MigrationInventory();if e!=nil{return e};return os.WriteFile(filepath.Join(out,"migration-inventory.json"),b,0600)
}

// Migration eleven: restored tombstones are distinguished from original
// privacy receipts. Never fabricate an original purge's actor, time or count.
const r11RecoverySQL = `
CREATE TABLE public.compliance_recovery_tombstones (
 scope TEXT NOT NULL, kind TEXT NOT NULL CHECK(kind IN ('DRAFT','AUDIT','JOB')),
 ref TEXT NOT NULL CHECK(char_length(ref) BETWEEN 1 AND 128),
 PRIMARY KEY(scope,kind,ref)
);
CREATE TABLE public.compliance_recovery_state (
 scope TEXT PRIMARY KEY, generation BIGINT NOT NULL CHECK(generation>0),
 target_digest TEXT NOT NULL CHECK(target_digest ~ '^[0-9a-f]{64}$'),
 challenge_digest TEXT NOT NULL CHECK(challenge_digest ~ '^[0-9a-f]{64}$'),
 challenge_count BIGINT NOT NULL CHECK(challenge_count BETWEEN 0 AND 100000)
);
DO $$ DECLARE t TEXT; BEGIN
 FOREACH t IN ARRAY ARRAY['compliance_recovery_tombstones','compliance_recovery_state'] LOOP
  EXECUTE format('ALTER TABLE public.%I ENABLE ROW LEVEL SECURITY',t);
  EXECUTE format('ALTER TABLE public.%I FORCE ROW LEVEL SECURITY',t);
  EXECUTE format('CREATE POLICY r11_scope ON public.%I USING (scope IN (SELECT publication_scope FROM public.compliance_database_bindings WHERE role_name=current_user))',t);
  EXECUTE format('REVOKE ALL ON public.%I FROM PUBLIC',t);
 END LOOP;
END $$;
ALTER TABLE public.compliance_publication_fences ADD CONSTRAINT r11_publication_digest CHECK(policy_digest ~ '^[0-9a-f]{64}$' AND dependency_digest ~ '^[0-9a-f]{64}$');
CREATE FUNCTION public.r11_no_reuse() RETURNS trigger LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog AS $$
DECLARE k TEXT; obj TEXT; s TEXT;
BEGIN
 IF TG_TABLE_NAME='compliance_durable_jobs' THEN
  k:='JOB';obj:=NEW.id;s:=NEW.scope;
  IF EXISTS(SELECT 1 FROM public.compliance_recovery_tombstones WHERE scope=s AND kind=k AND ref=obj) THEN RAISE EXCEPTION 'recovered tombstone'; END IF;
 ELSE
  IF TG_TABLE_NAME='compliance_auditor_access' THEN k:='AUDIT';obj:=NEW.id::text; ELSE k:='DRAFT';obj:=NEW.draft_id; END IF;
  IF EXISTS(SELECT 1 FROM public.compliance_database_bindings b JOIN public.compliance_recovery_tombstones z ON z.scope=b.publication_scope WHERE b.tenant=NEW.tenant AND b.domain=NEW.domain AND b.jurisdiction=NEW.jurisdiction AND z.kind=k AND z.ref=obj)
  OR (k='AUDIT' AND EXISTS(SELECT 1 FROM public.compliance_database_bindings b JOIN public.compliance_privacy_receipts z ON z.scope=b.publication_scope WHERE b.tenant=NEW.tenant AND b.domain=NEW.domain AND b.jurisdiction=NEW.jurisdiction AND z.kind=k AND z.ref=obj)) THEN RAISE EXCEPTION 'recovered tombstone'; END IF;
 END IF;
 RETURN NEW;
END $$;
REVOKE ALL ON FUNCTION public.r11_no_reuse() FROM PUBLIC;
DO $$ DECLARE t TEXT; BEGIN
 FOREACH t IN ARRAY ARRAY['compliance_author_heads','compliance_author_versions','compliance_review_heads','compliance_review_versions','compliance_auditor_access','compliance_durable_jobs'] LOOP
  EXECUTE format('CREATE TRIGGER r11_no_reuse BEFORE INSERT OR UPDATE ON public.%I FOR EACH ROW EXECUTE FUNCTION public.r11_no_reuse()',t);
 END LOOP;
END $$;
`
