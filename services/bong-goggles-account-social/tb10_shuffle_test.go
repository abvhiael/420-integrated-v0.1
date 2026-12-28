package social

import (
 "crypto/rand"
 "reflect"
 "testing"
 tb "github.com/420integrated/420-integrated/packages/tarabish"
)

func TestTB10SecureShuffle(t *testing.T) {
 seen := map[string]bool{}
 for i:=0;i<128;i++{
  var seed [32]byte
  if _,e:=rand.Read(seed[:]);e!=nil{t.Fatal(e)}
  deck,e:=tbDeck(seed,1);if e!=nil{t.Fatal(e)}
  again,e:=tbDeck(seed,1);if e!=nil||!reflect.DeepEqual(deck,again){t.Fatal("recovery shuffle mismatch",e)}
  next,e:=tbDeck(seed,2);if e!=nil||reflect.DeepEqual(deck,next){t.Fatal("next hand seed domain",e)}
  counts:=map[string]int{};key:=""
  for _,c:=range deck{counts[c]++;key+=c+":"}
  if len(deck)!=36||len(counts)!=36||seen[key]{t.Fatal("secure deck integrity")}
  for _,c:=range tb.Deck(){if counts[c]!=1{t.Fatal("duplicate/missing card",c)}}
  seen[key]=true
 }
 t.Log("TB10 SECURE SHUFFLE PASS: 128 cryptographic seeds, 128 valid distinct decks, deterministic recovery and hand domain separation")
}
