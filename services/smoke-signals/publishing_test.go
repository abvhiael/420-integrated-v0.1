package smokesignals

import (
 "net/http/httptest"
 "strings"
 "testing"
)

func TestSS04UnicodeAndTokens(t *testing.T){
 if !validParts([]string{strings.Repeat("🌿",2000)},false)||validParts([]string{strings.Repeat("🌿",2001)},false){t.Fatal("Unicode code point limit")}
 if !validParts([]string{"#日本語 @River_Daze https://example.org/a?q=2 🌈👩‍🎨\nhello"},false){t.Fatal("valid Unicode rejected")}
 if validParts([]string{"\x00"},true)||validParts([]string{"\u202eabc"},false)||validParts([]string{" \n"},false)||validParts(make([]string,13),true){t.Fatal("invalid content accepted")}
 tags,mentions,links:=signalTokens("#日本語 #Café #CAFÉ @River_Daze mail@example.org https://example.org/a?q=2. https://user@example.org/x javascript:alert(1)")
 if len(tags)!=2||tags[0]!="日本語"||tags[1]!="café"||len(mentions)!=1||mentions[0]!="river_daze"||len(links)!=1||links[0]!="https://example.org/a?q=2"{t.Fatalf("unexpected tokens %q %q %q",tags,mentions,links)}
}
func TestSS04StrictCommandValidation(t *testing.T){
 cmd:="8fd162d6-124b-4b3e-9c2a-268ca43c26ec"
 valid:=`{"commandId":"`+cmd+`","action":"create","parts":["🌿"],"audience":"private"}`
 for _,s:=range []string{valid,strings.Replace(valid,"private","friends",1)}{
  r:=httptest.NewRequest("POST",Origin+"/api/v1/signals/commands",strings.NewReader(s));r.Header.Set("Content-Type","application/json")
  var c SignalCommand
  if !strictSignal(r,&c){t.Fatal("valid JSON rejected")};e:=validateCommand(c)
  if (s==valid)!=(e==nil){t.Fatalf("validation mismatch %v",e)}
 }
 for _,extra:=range []string{`,"author":"forged"`,`,"subject":"forged"`,`,"publishedAt":"2000-01-01T00:00:00Z"`,`,"likes":200`,`,"reward":420`,`,"Audience":"public"`,`,"permissions":[]`}{
  s:=strings.TrimSuffix(valid,"}")+extra+"}";r:=httptest.NewRequest("POST",Origin+"/api/v1/signals/commands",strings.NewReader(s));r.Header.Set("Content-Type","application/json")
  if strictSignal(r,&SignalCommand{}){t.Fatal("authority or duplicate accepted",extra)}
 }
 for _,c:=range []SignalCommand{
  {CommandID:cmd,Action:"create",ID:cmd,Parts:[]string{"x"},Audience:"public"},
  {CommandID:cmd,Action:"create",Parts:[]string{"x"},Audience:"public",ParentID:cmd,ParentPart:0},
  {CommandID:cmd,Action:"publish",ID:cmd,Revision:0},
  {CommandID:cmd,Action:"delete",ID:cmd,Revision:1,Audience:"public"},
 }{if validateCommand(c)==nil{t.Fatal("invalid command accepted",c)}}
}
