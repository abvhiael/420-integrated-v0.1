package authority
import("context";"errors";"os";"os/exec";"strings";"testing";"time";"github.com/420integrated/420-integrated/media/node/ethadapter")
func TestDT13AnvilRights(t *testing.T){
 fixture:=strings.ToLower(os.Getenv("DT13_RIGHTS_FIXTURE"));if fixture==""{t.Skip("local Rights fixture not configured")};if !validHex(fixture,20){t.Fatal("bad fixture")}
 ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second);defer cancel()
 rpc,e:=ethadapter.NewHTTPRPC("http://127.0.0.1:8545",nil);if e!=nil{t.Fatal(e)}
 call:=func(selector string)[32]byte{t.Helper();var raw string;if e:=rpc.Call(ctx,"eth_call",[]any{map[string]any{"to":fixture,"data":selector},"latest"},&raw);e!=nil{t.Fatal(e)};w,e:=decodeWords(raw,1);if e!=nil{t.Fatal(e)};return w[0]}
 addr:=func(s string)string{t.Helper();a,e:=decodeAddress(call(s));if e!=nil{t.Fatal(e)};return a}
 reader,e:=NewEthereumRightsReader(rpc,addr("0x71a97305"),addr("0xdcc59b6f"),addr("0xf887ea40"),"0xcfe965df","0xbd66528a","0x29f530e5","0x212333a3");if e!=nil{t.Fatal(e)}
 guard:=Guard{Rights:reader};holder:=Actor{Wallet:fixture};licensee:=Actor{Wallet:"0x0000000000000000000000000000000000000b0b"};b:=Binding{SubjectID:word(1),ProvenanceHash:word(2),RightID:word(3)}
 if e=guard.AuthorizePublication(ctx,holder,b);e!=nil{t.Fatal(e)}
 if e=guard.AuthorizePublication(ctx,licensee,b);!errors.Is(e,ErrRightsHolder){t.Fatal(e)}
 wrong:=b;wrong.ProvenanceHash=word(99);if e=guard.AuthorizePublication(ctx,holder,wrong);!errors.Is(e,ErrProvenanceMismatch){t.Fatal(e)}
 reuse:=b;reuse.LicenseID=call("0x8d107ff5");reuse.ScopeHash=word(5);if e=guard.AuthorizeReuse(ctx,licensee,reuse);e!=nil{t.Fatal(e)}
 other:=reuse;other.LicenseID=call("0xc0f1599b");if e=guard.AuthorizeReuse(ctx,licensee,other);!errors.Is(e,ErrLicenseDenied){t.Fatal(e)}
 wrongScope:=reuse;wrongScope.ScopeHash=word(6);if e=guard.AuthorizeReuse(ctx,licensee,wrongScope);!errors.Is(e,ErrLicenseDenied){t.Fatal(e)}
 send:=func(method string){t.Helper();cmd:=exec.CommandContext(ctx,"cast","send","--rpc-url","http://127.0.0.1:8545","--unlocked","--from","0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266",fixture,method);if out,e:=cmd.CombinedOutput();e!=nil{t.Fatalf("%v %s",e,out)}}
 send("revokeFixture()");if e=guard.AuthorizeReuse(ctx,licensee,reuse);!errors.Is(e,ErrLicenseDenied){t.Fatal(e)}
 send("transferFixture()");if e=guard.AuthorizePublication(ctx,holder,b);!errors.Is(e,ErrRightsHolder){t.Fatal(e)};if e=guard.AuthorizePublication(ctx,licensee,b);e!=nil{t.Fatal(e)}
}
