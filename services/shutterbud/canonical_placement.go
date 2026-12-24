package shutterbud

import (
 "context"
 "encoding/json"
 "errors"
 "io"
 "os"
 "path/filepath"
 "strings"

 provider "github.com/420integrated/420-integrated/execution/storage"
 "github.com/420integrated/420-integrated/media/authority"
 media "github.com/420integrated/420-integrated/media/storage"
)
var ErrPlacementUnavailable=errors.New("approved canonical placement unavailable")

// PlacementApproval is operator-side input, never a browser payload. It is
// created only after the actual Wallet/Resource reservation/commitment and
// Rights handoff; VerifyMediaPlacement still independently reads canonical state.
type PlacementApproval struct {
 Subject string
 AssetID string
 MIME string
 SHA256 string
 Size uint64
 ProviderKey string
 Placement provider.MediaPlacement
 Binding authority.Binding
}
type ApprovedProvider struct {
 Provider provider.MediaProvider
 Guard authority.Guard
 // Must be the existing authoritative provider process's runtime, never
 // a second app-owned Runtime pointed at the same underlying FileStore.
 RetirementRuntime *provider.Runtime
}
// ApprovedPlacementResolver reads the current operator-managed directory
// with strict exact matching. The provider map is trusted startup composition;
// no client can alter a provider address, credential, Rights binding or wallet.
func ApprovedPlacementResolver(path string,providers map[string]ApprovedProvider)(func(context.Context,string,string,string,string,uint64)(media.CanonicalShutterBud,error),error){
 if !filepath.IsAbs(path)||len(providers)==0{return nil,ErrInvalid}
 frozen:=map[string]ApprovedProvider{}
 for k,p:=range providers{if k==""||strings.TrimSpace(k)!=k||p.Guard.Rights==nil||p.Provider.Discovery==nil{return nil,ErrInvalid};frozen[k]=p}
 return func(ctx context.Context,subject,id,mime,sha string,size uint64)(media.CanonicalShutterBud,error){
  var empty media.CanonicalShutterBud
  if ctx.Err()!=nil{return empty,ctx.Err()}
  st,e:=os.Lstat(path);if e!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0077!=0||st.Size()>4*1024*1024{return empty,ErrPlacementUnavailable}
  file,e:=os.Open(path);if e!=nil{return empty,ErrPlacementUnavailable};defer file.Close()
  actual,e:=file.Stat();if e!=nil||!os.SameFile(st,actual)||!actual.Mode().IsRegular()||actual.Mode().Perm()&0077!=0{return empty,ErrPlacementUnavailable}
  decoder:=json.NewDecoder(io.LimitReader(file,4*1024*1024+1));decoder.DisallowUnknownFields()
  var rows []PlacementApproval;if decoder.Decode(&rows)!=nil||decoder.Decode(new(any))!=io.EOF||len(rows)>2000{return empty,ErrPlacementUnavailable}
  var match *PlacementApproval
  for i:=range rows{a:=rows[i];if a.AssetID==id{if match!=nil{return empty,ErrPlacementUnavailable};match=&rows[i]}}
  if match==nil||match.Subject!=subject||match.MIME!=mime||match.SHA256!=sha||match.Size!=size||match.Placement.Object.ShardRoot!=sha||match.Placement.Object.SizeBytes!=size{return empty,ErrPlacementUnavailable}
  p,ok:=frozen[match.ProviderKey];if !ok{return empty,ErrPlacementUnavailable}
  return media.CanonicalShutterBud{Transport:media.CanonicalVideo{Provider:p.Provider,Placement:match.Placement,Guard:p.Guard,Binding:match.Binding,AssetID:id,RetirementRuntime:p.RetirementRuntime}},nil
 },nil
}
