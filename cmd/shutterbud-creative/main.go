// Offline operator-only creative preparation. No network calls or signing.
package main
import("context";"encoding/json";"fmt";"io";"os";sb "github.com/420integrated/420-integrated/services/shutterbud")
func main(){
 var input struct{Creative sb.SponsoredCreative; Assets []sb.SponsoredAsset}
 r:=io.LimitReader(os.Stdin,90*1024*1024+1);d:=json.NewDecoder(r);d.DisallowUnknownFields()
 if d.Decode(&input)!=nil||d.Decode(&struct{}{})!=io.EOF{fmt.Fprintln(os.Stderr,"invalid local creative input");os.Exit(1)}
 v,a,e:=sb.PrepareSponsoredCreative(context.Background(),input.Creative,input.Assets);if e!=nil{fmt.Fprintln(os.Stderr,"creative normalization or policy validation failed");os.Exit(1)}
 result:=struct{Creative sb.SponsoredCreative;Assets []sb.SponsoredAsset;Metadata string}{v,a,sb.SponsoredDigest(v)}
 if json.NewEncoder(os.Stdout).Encode(result)!=nil{os.Exit(1)}
}
