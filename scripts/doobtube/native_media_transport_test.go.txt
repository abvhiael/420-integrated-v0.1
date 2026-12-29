// Copied into media/api only by the focused DT-R03 qualification harness.
package api
import (
 "os/exec"
 "os"
 "testing"
)
func TestDoobTubeNativePythonSecureHTTP(t *testing.T) {
 ts:=secureServerFixture(t)
 defer ts.Close()
 code := "import sys; from doobtube.integrations.transport import Endpoint,Transport,NativeError; from doobtube.integrations.native import MediaClient; c=MediaClient(Transport(Endpoint(sys.argv[1],'127.0.0.1',True)),420,'testnet'); assert c.compatibility()['chain_id']==420; assert c.assets()['items'][0]['id']=='asset-1'; assert c.search('Media')['items'][0]['id']=='search-1'; assert c.search('absent')['items']==[]; assert c.unsubscribe('subscription-1','CREATOR','creator','native-delete')['deleted'] is True; p={'id':'asset-1','owner_ref':'CREATOR','mime_type':'video/mp4','visibility':'PRIVATE','provenance_ref':'prov','object_id':'obj','manifest_id':'manifest','shard_index':0,'shard_root':'aaaaaaaa','size_bytes':42,'commitment_id':'commit','preconditions':{'agreement_id':'agreement','capacity_reservation_id':'capacity','commitment_id':'commit'}}; assert c.prepare_upload(p,'creator','native-1')['asset']['id']=='asset-1'; exec(\"try:\\n c.prepare_upload(dict(p,owner_ref='OTHER'),'creator','native-2')\\nexcept NativeError as e:\\n assert e.status==403\\nelse:\\n raise AssertionError('actor substitution accepted')\"); exec(\"try:\\n c.prepare_upload(p,'invalid','native-3')\\nexcept NativeError as e:\\n assert e.status==401\\nelse:\\n raise AssertionError('bad session accepted')\")"
 cmd:=exec.Command("python3","-c",code,ts.URL)
 cmd.Env=append(os.Environ(),"PYTHONPATH=../..")
 result,err:=cmd.CombinedOutput()
 if err!=nil {t.Fatalf("native client: %v %s",err,result)}
}
