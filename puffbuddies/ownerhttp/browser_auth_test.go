package ownerhttp

import (
 "bufio"
 "encoding/hex"
 "encoding/json"
 "encoding/pem"
 "os"
 "os/exec"
 "path/filepath"
 "testing"

 account "github.com/420integrated/420-integrated/services/420id"
)

func TestPBR06ActualBrowserAuthJourney(t *testing.T) { runAuthJourney(t,false,"") }
func TestPBR15ActualNativeAuthJourney(t *testing.T) { runAuthJourney(t,true,"android-v1") }
func TestPBR16ActualIOSAuthJourney(t *testing.T) { runAuthJourney(t,true,"ios-v1") }
func runAuthJourney(t *testing.T,native bool,client string) {
 x:=setup(t)
 cert:=pem.EncodeToMemory(&pem.Block{Type:"CERTIFICATE",Bytes:x.server.Certificate().Raw})
 file:=filepath.Join(t.TempDir(),"ca.pem");if e:=os.WriteFile(file,cert,0600);e!=nil{t.Fatal(e)}
 cmd:=exec.Command("python3","-m","puffbuddies.tests.pb_r06_actual_browser")
 cmd.Dir=filepath.Join("..","..")
 cmd.Env=append(os.Environ(),"SSL_CERT_FILE="+file,"PB_R06_OWNER_ORIGIN="+x.server.URL,
  "PB_R06_ADDRESS="+x.walletKey.Address(),"PB_R06_WALLET_READ="+x.cfg.ReadCredentials["420Wallet"],
  "PB_R06_IDENTITY_READ="+x.cfg.ReadCredentials["420Identity"],"PB_R06_NOTIFICATIONS_READ="+x.cfg.ReadCredentials["420Notifications"],
  "PB_R06_WALLET_CONTROL="+x.cfg.ControlCredentials["420Wallet"])
 if native { cmd.Env=append(cmd.Env,"PB_R15_NATIVE_ONLY=1","PB_NATIVE_CLIENT="+client) }
 cmd.Stderr=os.Stderr
 out,e:=cmd.StdoutPipe();if e!=nil{t.Fatal(e)}
 in,e:=cmd.StdinPipe();if e!=nil{t.Fatal(e)}
 if e=cmd.Start();e!=nil{t.Fatal(e)}
 defer func(){_ =in.Close();_ =cmd.Process.Kill()}()
 scanner:=bufio.NewScanner(out);encoder:=json.NewEncoder(in);done:=false
 for scanner.Scan(){
  var request struct{Kind,Message,Profile,Decision string;Revision uint64;Revoked bool}
  if e=json.Unmarshal(scanner.Bytes(),&request);e!=nil{t.Fatal(e)}
  switch request.Kind{
  case "sign":
   ch:=account.PBWalletChallenge{Message:request.Message}
   sig,e:=x.walletKey.SignDigest(ch.SigningDigest());if e!=nil{t.Fatal(e)}
   if e=encoder.Encode(map[string]string{"signature":"0x"+hex.EncodeToString(sig)});e!=nil{t.Fatal(e)}
  case "issue":
   a:=assertion();a.Profile=request.Profile;a.Decision=request.Decision;a.Revision=request.Revision;a.Revoked=request.Revoked
   x.post(t,"/control/420Identity/admit",x.cfg.ControlCredentials["420Identity"],signed(a,x.identityKey),200,nil)
   if e=encoder.Encode(map[string]bool{"accepted":true});e!=nil{t.Fatal(e)}
  case "done":done=true
  default:t.Fatal("unknown qualification stage")
  }
 }
 if e=scanner.Err();e!=nil{t.Fatal(e)}
 if e=cmd.Wait();e!=nil||!done{t.Fatalf("actual browser authentication journey incomplete: %v",e)}
 if native { t.Log("PB-R15 actual TLS native Wallet proof, independent Identity, bearer admission, replay denial and browser/native revocation PASS") } else { t.Log("PB-R06 actual TLS Wallet signing, independent signed Identity admission, browser cookie, account recovery, rotation and cross-client revocation PASS") }
}
