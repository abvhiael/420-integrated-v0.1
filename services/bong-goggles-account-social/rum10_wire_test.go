package social

import (
 "encoding/json"
 "strings"
 "testing"
 ru "github.com/420integrated/420-integrated/packages/rummy"
)

func TestRUM10WireBoundary(t *testing.T){
 good:=json.RawMessage(`{"variant":"joker","kind":"hands","target":1}`)
 if c,ok:=rummyWireConfig(good);!ok||c.Variant!="joker"||c.Target!=1{t.Fatal("valid config rejected")}
 for _,raw:=range []string{`{"variant":"classic","variant":"joker","kind":"hands","target":1}`,`{"Variant":"joker","kind":"hands","target":1}`,`{"variant":"joker","Kind":"hands","target":1}`,`{"variant":"joker","kind":"hands","target":1,"Target":5}`,`{"variant":"joker","kind":"hands","target":1.5}`,`{"variant":"joker","kind":"hands","target":null}`,`{"variant":"joker","kind":"hands","target":1,"score":99}`,`null`,`[]`,`{}`,`{"variant":"joker","kind":"points","target":1}`}{if _,ok:=rummyWireConfig(json.RawMessage(raw));ok{t.Fatal("unsafe config accepted",raw)}}
 id:="7c028a6a-85f6-4c0d-a298-67c50df0079d"
 for _,p:=range []string{`null`,`[]`,`{"cardId":"clubs-a","cardId":"clubs-k"}`,`{"cards":[{"id":"clubs-a","id":"clubs-k","as":null}]}`,strings.Repeat(" ",3501)}{if rummyRequestOK(RummyRequest{Version:ru.Version,RequestID:id,ExpectedRevision:1,Type:"DISCARD",Payload:json.RawMessage(p)}){t.Fatal("unsafe action admitted",p[:min(100,len(p))])}}
 for _,k:=range []string{"START","EXPIRE","WAGER","REWARD","TRANSFER",""}{if rummyRequestOK(RummyRequest{Version:ru.Version,RequestID:id,ExpectedRevision:1,Type:k,Payload:json.RawMessage("{}")}){t.Fatal("authority-only command",k)}}
 t.Log("RUM10 CANONICAL WIRE PASS")
}
