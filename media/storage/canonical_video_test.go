package storage
import("context";"errors";"testing";storage420 "github.com/420integrated/420-integrated/sdk/storage420")
func TestSS07CanonicalVideoRequiresVerifiedMediaActor(t *testing.T){
 v:=CanonicalVideo{AssetID:"fixture"}
 ctx:=context.Background()
 if _,e:=v.PrepareUpload(ctx,storage420.UploadPrepareRequest{});!errors.Is(e,ErrAccessDenied){t.Fatal(e)}
 if _,e:=v.Manifest(ctx,"fixture");!errors.Is(e,ErrAccessDenied){t.Fatal(e)}
 if _,e:=v.Ingest(ctx,storage420.UploadPlan{},nil);!errors.Is(e,ErrAccessDenied){t.Fatal(e)}
 if _,e:=v.Retrieve(ctx,storage420.RetrieveRequest{});!errors.Is(e,ErrAccessDenied){t.Fatal(e)}
 if body,e:=v.Read(ctx,Asset{});!errors.Is(e,ErrAccessDenied)||body!=nil{t.Fatal("unauthorized read",e)}
}
