package complianceauth

import (
 "context"
 "crypto/ed25519"
 "encoding/base64"
 "encoding/json"
 "fmt"
 "os"
 "os/exec"
 "path/filepath"
 "testing"
)

type r15FenceReader struct{store *PostgreSQLPublicationStore}
func(r r15FenceReader)ReadCurrentPolicy(ctx context.Context,s string)(PublicationFence,error){return r.store.Load(ctx,s)}
type r15Stage struct{Number int;Name,Digest string}
type r15Report struct{FixtureBoundaries []string;Stages []r15Stage;Records []json.RawMessage}
func(r *r15Report)add(t *testing.T,n int,name string,v any){
 t.Helper();if n!=len(r.Stages)+1{t.Fatal("noncontinuous stage")}
 b,e:=json.Marshal(v);if e!=nil{t.Fatal(e)}
 r.Stages=append(r.Stages,r15Stage{n,name,Digest(b)});r.Records=append(r.Records,json.RawMessage(b))
 t.Logf("COMP_R15_STAGE_PASS %02d %s %s",n,name,Digest(b))
}
func(r r15Report)write(t *testing.T){
 t.Helper();if len(r.Stages)!=14{t.Fatal("incomplete journey")}
 out:=os.Getenv("COMP_R15_OUT");if !filepath.IsAbs(out){t.Fatal("absolute evidence output required")}
 b,e:=json.MarshalIndent(struct{FixtureBoundaries []string;Stages []r15Stage}{r.FixtureBoundaries,r.Stages},"","  ");if e!=nil{t.Fatal(e)};if e=os.WriteFile(filepath.Join(out,"unified-journey.json"),b,0600);e!=nil{t.Fatal(e)}
 // Write each exact canonical byte sequence (not re-indented JSON) so an
 // independent verifier can recompute every stage digest.
 for i,raw:=range r.Records{if Digest(raw)!=r.Stages[i].Digest{t.Fatal("stage digest")};if e=os.WriteFile(filepath.Join(out,fmt.Sprintf("stage-%02d.json",i+1)),raw,0600);e!=nil{t.Fatal(e)}}
}
func r15ConsumerVerify(t *testing.T,dir string,env RM06Envelope,req RM06Request,pub ed25519.PublicKey,f PublicationFence,deny bool){
 t.Helper()
 b,e:=json.Marshal(struct{Envelope RM06Envelope;Request RM06Request;PublicKey string;Scope string;Sequence,Epoch uint64;Deny bool}{env,req,base64.RawURLEncoding.EncodeToString(pub),f.Scope,f.Sequence,f.RevocationEpoch,deny});if e!=nil{t.Fatal(e)}
 path:=filepath.Join(dir,"consumer.json");if e=os.WriteFile(path,b,0600);e!=nil{t.Fatal(e)}
 cmd:=exec.Command("python3","-m","doobr.storage.tests.comp_r15_receipt",path);cmd.Dir="../..";raw,e:=cmd.CombinedOutput();if e!=nil{t.Fatal("actual DOOBr verifier",string(raw),e)}
 t.Log(string(raw))
}
func TestR15UnifiedSourceToAudit(t *testing.T){r03OperationalQualification(t,false,false,false,true)}
