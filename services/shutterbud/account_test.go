package shutterbud
import("testing";"strings")
func TestSB03ProfileValidation(t *testing.T){
 good:=Input{Handle:"  Artist_01 ",DisplayName:" Photographer ",Classification:"personal"}
 v,e:=normalize(good);if e!=nil||v.Handle!="artist_01"||v.DisplayName!="Photographer"||v.Public||v.Discoverable{t.Fatal("private defaults",v,e)}
 for _,kind:=range []string{"personal","creator","business"}{x:=good;x.Classification=kind;if _,e=normalize(x);e!=nil{t.Fatal(kind,e)}}
 for _,mutate:=range []func(*Input){func(x *Input){x.Handle="admin"},func(x *Input){x.Handle="bad/handle"},func(x *Input){x.Classification="moderator"},func(x *Input){x.Discoverable=true},func(x *Input){x.DisplayName="\u202eabc"},func(x *Input){x.Bio=strings.Repeat("a",501)},func(x *Input){x.DisplayName=""}}{x:=good;mutate(&x);if _,e=normalize(x);e==nil{t.Fatal("accepted invalid profile",x)}}
}
