package main
import("context";"encoding/json";"io";"log";"os";"time";ss "github.com/420integrated/420-integrated/services/smoke-signals")
func main(){
 if len(os.Args)!=2{log.Fatal("usage: smokesignals-registration approved-registration.json")}
 st,e:=os.Lstat(os.Args[1]);if e!=nil||!st.Mode().IsRegular()||st.Mode().Perm()&0077!=0||st.Size()>65536{log.Fatal("unsafe approved registration file")}
 f,e:=os.Open(os.Args[1]);if e!=nil{log.Fatal("registration input unavailable")};defer f.Close()
 var in struct{Registry ss.EcosystemRegistryConfig;DescriptorHash string}
 d:=json.NewDecoder(io.LimitReader(f,65537));d.DisallowUnknownFields();if d.Decode(&in)!=nil||d.Decode(new(any))!=io.EOF{log.Fatal("invalid approved registration input")}
 ctx,cancel:=context.WithTimeout(context.Background(),25*time.Second);defer cancel()
 proposal,e:=ss.PrepareRegistration(ctx,in.Registry,in.DescriptorHash);if e!=nil{log.Fatal("canonical registration proposal unavailable")}
 if json.NewEncoder(os.Stdout).Encode(proposal)!=nil{log.Fatal("proposal output failed")}
}
