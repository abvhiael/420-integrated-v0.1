package shutterbud
import "testing"
func TestSB05CommandValidation(t *testing.T){
 id:="9ab44b25-a582-42bd-b5f0-d4fb05a42301"
 good:=pubCommand{ID:id,Action:"create",Audience:"private",Caption:"Film photograph",Hashtags:[]string{"film"},Mentions:[]string{"artist"}}
 if e:=validatePub(good);e!=nil{t.Fatal(e)}
 for _,mutate:=range []func(*pubCommand){func(c *pubCommand){c.Audience="everyone"},func(c *pubCommand){c.Hashtags=[]string{"film","film"}},func(c *pubCommand){c.Mentions=[]string{"bad/handle"}},func(c *pubCommand){c.Country="CA";c.Region="Regina"},func(c *pubCommand){c.Country="CA";c.Region="49.0000";c.LocationConsent=true},func(c *pubCommand){c.Post=id},func(c *pubCommand){c.ID="not-uuid"},func(c *pubCommand){c.Action="publish"}}{c:=good;mutate(&c);if e:=validatePub(c);e==nil{t.Fatalf("accepted invalid command %+v",c)}}
}
