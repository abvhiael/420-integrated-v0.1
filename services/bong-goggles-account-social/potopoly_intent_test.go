package social

import (
 "encoding/json"
 "strings"
 "testing"
)

func TestPT15IntentBoundary(t *testing.T) {
 for _,raw:=range []string{`{"kind":"roll"}`,`{"kind":"bid","amount":10}`,`{"kind":"offer-trade","other":1,"give":[3],"take":[],"giveCash":50,"takeCash":0,"giveCards":[],"takeCards":[5]}`,`{"kind":"use-release","card":5}`} {
  if !pt15ValidIntent(json.RawMessage(raw)) {t.Fatalf("valid intent rejected: %s",raw)}
 }
 for _,raw:=range []string{`null`,`[]`,`{"kind":"roll","kind":"buy"}`,`{"kind":"bid","amount":1,"amount":100}`,`{"kind":"bid","amount":1,"Amount":100}`,`{"kind":"bid","amount":null}`,`{"kind":"bid","amount":-1}`,`{"kind":"bid","amount":9007199254740992}`,`{"kind":"offer-trade","give":[null]}`,`{"kind":"offer-trade","give":[{"space":1}]}`,`{"kind":"roll","d1":6,"d2":6}`,`{"kind":"roll","actor":1}`,`{"kind":"roll","state":{}}`,`{"kind":"draw-card","card":1}`,`{"kind":"roll"}{}`,`{"kind":"roll","extra":"`+strings.Repeat("x",4096)+`"}`} {
  if pt15ValidIntent(json.RawMessage(raw)) {t.Fatalf("invalid intent accepted: %.120s",raw)}
 }
}
