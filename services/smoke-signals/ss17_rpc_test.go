package smokesignals
import("context";"net/http";"net/http/httptest";"strings";"testing")
func TestSS17MalformedCanonicalRPC(t *testing.T){
 for _,body:=range []string{
  `{"jsonrpc":"2.0","id":1,"result":"0x1","Result":"0x2"}`,
  `{"jsonrpc":"2.0","id":1,"result":{"Hash":"first","hash":"second"}}`,
  `{"jsonrpc":"2.0","id":1,"result":null}`,
  `{"jsonrpc":"2.0","id":2,"result":"0x1"}`,
  `{"jsonrpc":"2.0","id":1,"result":"0x1","error":{"code":1}}`,
  `{"jsonrpc":"2.0","id":1,"result":"0x1"}{}`,
  "{\"jsonrpc\":\"2.0\",\"id\":1,\"result\":\""+string([]byte{255})+"\"}",
 }{srv:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){_,_=w.Write([]byte(body))}));c:=RewardConfig{RPC:srv.URL,client:srv.Client()};var out any;e:=c.rpc(context.Background(),"eth_chainId",[]any{},&out);srv.Close();if e==nil{t.Fatalf("ambiguous response accepted: %q",body)}}
 srv:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){_,_=w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"number":"0x1","extra":"canonical metadata"}}`))}));defer srv.Close()
 c:=RewardConfig{RPC:srv.URL,client:srv.Client()};var out struct{Number string};if e:=c.rpc(context.Background(),"eth_getBlockByNumber",[]any{},&out);e!=nil||out.Number!="0x1"{t.Fatal("valid canonical response rejected",e)}
 if !rewardQuantity.MatchString("0x"+strings.Repeat("f",64))||rewardQuantity.MatchString("0x"+strings.Repeat("f",65))||rewardQuantity.MatchString("0x01"){t.Fatal("uint256 quantity boundary")}
}
