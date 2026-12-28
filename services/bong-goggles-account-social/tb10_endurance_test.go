package social

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	tb "github.com/420integrated/420-integrated/packages/tarabish"
)

// The corpus contains real authoritative bot commands, not a simulated rules
// implementation. JS independently replays the complete JSON command stream.
type tb10Step struct {
	Actor   int             `json:"actor"`
	Command json.RawMessage `json:"command"`
}
type tb10Fixture struct {
	ID      string    `json:"id"`
	Profile tb.Profile `json:"profile"`
	Dealer  int       `json:"dealer"`
	Deck    []string  `json:"deck"`
	Steps   []tb10Step `json:"steps"`
	Digest  string    `json:"digest"`
	Hands   int       `json:"hands"`
	Match   bool      `json:"match"`
}
type tb10Stats struct {
	Hands       int                       `json:"hands"`
	Matches     int                       `json:"matches"`
	Commands    int                       `json:"commands"`
	Plays       int                       `json:"plays"`
	Projections int                       `json:"projections"`
	Fixtures    int                       `json:"fixtures"`
	Counters    map[string]map[string]int `json:"counters"`
	Failures    map[string]int            `json:"failures"`
	ElapsedMS   int64                     `json:"elapsedMs"`
}
func (s *tb10Stats) count(group, name string) {
	if s.Counters[group] == nil {
		s.Counters[group] = map[string]int{}
	}
	s.Counters[group][name]++
}
func tb10JSON(t *testing.T, v any) []byte {
	t.Helper()
	b, e := json.Marshal(v)
	if e != nil { t.Fatal(e) }
	var normalized any
	if e = json.Unmarshal(b, &normalized); e != nil { t.Fatal(e) }
	b, e = json.Marshal(normalized)
	if e != nil { t.Fatal(e) }
	return b
}
func tb10Equal(t *testing.T, a, b any, label string) {
	t.Helper()
	if !bytes.Equal(tb10JSON(t, a), tb10JSON(t, b)) { t.Fatal(label, a, b) }
}
func tb10Check(t *testing.T, s tb.State, h hash.Hash, events, ids []string, stats *tb10Stats) {
	t.Helper()
	live := []string{}
	for i, cards := range s.Hands {
		live = append(live, cards...)
		if s.Trump == nil { live = append(live, s.Packets[i].Kitty...) }
	}
	for _, tr := range s.CompletedTricks {
		if len(tr.Plays) != 4 { t.Fatal("incomplete archived trick") }
		for _, p := range tr.Plays { live = append(live, p.Card) }
	}
	if len(s.CurrentTrick) != 4 {
		for _, p := range s.CurrentTrick { live = append(live, p.Card) }
	}
	counts := map[string]int{}
	for _, c := range live { counts[c]++ }
	if len(live) != 36 || len(counts) != 36 { t.Fatal("card conservation", s.MatchID, s.Version) }
	for _, c := range tb.Deck() { if counts[c] != 1 { t.Fatal("duplicate/missing card", c) } }
	vw := []map[string]any{}
	for actor := -1; actor < 4; actor++ {
		v := tb.Project(s, actor)
		for _, k := range []string{"seed","hands","packets","claims","captured","history"} {
			if _, ok := v[k]; ok { t.Fatal("private field", k) }
		}
		own, kitty := []string{}, []string{}
		if actor >= 0 {
			own = s.Hands[actor]
			if s.Trump != nil { kitty = s.Packets[actor].Kitty }
		}
		tb10Equal(t, v["ownCards"], own, "seat hand isolation")
		tb10Equal(t, v["ownKitty"], kitty, "kitty isolation")
		if actor < 0 || (s.Phase != "hand_complete" && s.Phase != "match_complete") {
			if v["completedDeal"] != nil { t.Fatal("early or outsider deal disclosure") }
		}
		vw = append(vw, v)
		stats.Projections++
	}
	h.Write(tb10JSON(t, map[string]any{"state":s,"views":vw,"events":events,"eventIds":ids}))
	h.Write([]byte("\n"))
}
func tb10Play(t *testing.T, enc *json.Encoder, key string, match bool, n int, stats *tb10Stats) {
	t.Helper()
	start := time.Now()
	seed := sha256.Sum256([]byte(key))
	rules := tarabishRules{}
	f, e := rules.InitialVariant(seed, 4, "untimed", NewRuleBudget(100000))
	if e != nil { t.Fatal(key, e) }
	s, e := tbRestore(f)
	if e != nil { t.Fatal(key, e) }
	deck, e := tbDeck(seed, 1)
	if e != nil { t.Fatal(e) }
	fixture := tb10Fixture{ID:s.MatchID, Profile:s.Profile, Dealer:s.Dealer, Deck:deck, Steps:[]tb10Step{}}
	h := sha256.New()
	tb10Check(t, s, h, []string{}, []string{}, stats)
	levels := []string{"easy","medium","hard"}
	for step := 0; step < 8192; step++ {
		if s.Phase == "match_complete" || (!match && s.Phase == "hand_complete") { break }
		seat := tbTurn(s)
		if seat < 0 || seat >= 4 { t.Fatal("invalid active seat", key, s.Phase) }
		level := levels[(n+seat)%len(levels)]
		legal, e := rules.Legal(f, seat, NewRuleBudget(100000))
		if e != nil || len(legal) == 0 { t.Fatal("legal options", key, e) }
		view, e := rules.View(f, seat)
		if e != nil { t.Fatal(e) }
		move, e := (tarabishBot{level}).ChooseMove(view, level, legal, NewRuleBudget(100000))
		if e != nil { t.Fatal("AI decision", key, e) }
		found := false
		for _, v := range legal { if bytes.Equal(v, move) { found = true; break } }
		if !found { t.Fatal("AI returned illegal action", key) }
		var m tarabishMove
		if !strictRuleJSON(move,&m) { t.Fatal("invalid bot encoding", key) }
		if m.Type == "play" || m.Type == "call" || m.Type == "pass" { stats.count("difficulty", level) }
		if m.Type == "play" { stats.Plays++ }
		if m.Type == "call" { stats.count("trump", m.Suit); stats.count("calls", "call") }
		if m.Type == "pass" { stats.count("calls", "pass") }
		cmd, actor, e := tbCommand(s, m, seed)
		if e != nil { t.Fatal(e) }
		before := s
		result := tb.Apply(s,cmd,actor)
		if !result.Accepted || result.Error != nil || result.Version != before.Version+1 { t.Fatal("illegal or invalid transition", key, step, result.Error) }
		for i, id := range result.EventIDs { if id != fmt.Sprintf("%d:%d",result.Version,i) { t.Fatal("duplicate event ID",key,id) } }
		s = result.State
		settled := 0
		for _, ev := range result.Events {
			stats.count("events", ev)
			if ev == "hand_settled" { settled++ }
		}
		if settled > 1 { t.Fatal("duplicate score award",key) }
		if settled == 1 {
			hh := s.LastHandResult
			if hh == nil || hh.HandNumber != s.HandNumber || s.TrickPoints[0]+s.TrickPoints[1] != 162 || len(s.CompletedTricks) != 9 || !s.LastBonus || !s.RunResolved { t.Fatal("incomplete settlement",key) }
			award, e := tb.Settle(hh.Raw, hh.CallerTeam)
			if e != nil || award.Award != hh.Award || award.Outcome != hh.Outcome { t.Fatal("incorrect award",key) }
			for i := 0; i < 2; i++ { if s.Scores[i] != before.Scores[i]+hh.Award[i] { t.Fatal("score conservation",key) } }
			stats.Hands++
			fixture.Hands++
			stats.count("outcome",hh.Outcome)
			stats.count("handScore",fmt.Sprintf("%d:%d",hh.Award[0],hh.Award[1]))
			stats.count("runPoints",fmt.Sprint(s.RunAward[0]+s.RunAward[1]))
			stats.count("bellaPoints",fmt.Sprint(s.BellaAward[0]+s.BellaAward[1]))
		} else if s.Scores != before.Scores { t.Fatal("score changed outside settlement",key) }
		// Match the production adapter snapshot: journal owns full past history.
		s.History = []tb.HandHistory{}
		f,e = tbFrame(f,s)
		if e != nil { t.Fatal(e) }
		fixture.Steps = append(fixture.Steps,tb10Step{Actor:actor,Command:cmd})
		stats.Commands++
		tb10Check(t,s,h,result.Events,result.EventIDs,stats)
	}
	if match {
		if s.Phase != "match_complete" || s.WinnerTeam == nil || s.Scores[*s.WinnerTeam] < 500 { t.Fatal("match did not finish",key,s.Phase) }
		fixture.Match = true
		stats.Matches++
		stats.count("matchHands",strconv.Itoa(fixture.Hands))
		stats.count("matchDurationMs",strconv.FormatInt(time.Since(start).Milliseconds()/100*100,10))
	} else if fixture.Hands != 1 || s.Phase != "hand_complete" { t.Fatal("standalone hand did not settle",key) }
	fixture.Digest = hex.EncodeToString(h.Sum(nil))
	if e := enc.Encode(fixture); e != nil { t.Fatal(e) }
	stats.Fixtures++
}
func TestTB10Endurance(t *testing.T) {
	if os.Getenv("TB10_SHARD") == "" { t.Skip("TB-10 explicit qualification only") }
	shard,e := strconv.Atoi(os.Getenv("TB10_SHARD"))
	if e != nil || shard < 0 || shard >= 10 { t.Fatal("invalid shard") }
	out := os.Getenv("TB10_EVIDENCE")
	if out == "" { t.Fatal("evidence directory required") }
	if e = os.MkdirAll(out,0700); e != nil { t.Fatal(e) }
	file,e := os.Create(filepath.Join(out,"fixtures.jsonl.gz"))
	if e != nil { t.Fatal(e) }
	b := bufio.NewWriterSize(file,256*1024)
	z := gzip.NewWriter(b)
	enc := json.NewEncoder(z)
	stats := tb10Stats{Counters:map[string]map[string]int{},Failures:map[string]int{"illegalAIPlays":0,"duplicateOrMissingCards":0,"invalidTransitions":0,"duplicateScoreAwards":0,"parityFailures":0,"unauthorizedDisclosures":0,"unhandledExceptions":0}}
	start := time.Now()
	targetHands, targetMatches := 10000, 1000
	if os.Getenv("TB10_SMOKE") == "1" { targetHands, targetMatches = 20, 2 }
	for n := 0; n < targetMatches; n++ {
		tb10Play(t,enc,fmt.Sprintf("tb10:%d:match:%d",shard,n),true,n,&stats)
	}
	if stats.Hands > targetHands { t.Fatal("match hands exceeded shard allocation") }
	for n := 0; stats.Hands < targetHands; n++ {
		tb10Play(t,enc,fmt.Sprintf("tb10:%d:hand:%d",shard,n),false,n,&stats)
	}
	if stats.Hands != targetHands || stats.Matches != targetMatches || stats.Plays != targetHands*36 { t.Fatal("coverage target",stats) }
	if e = z.Close(); e != nil { t.Fatal(e) }
	if e = b.Flush(); e != nil { t.Fatal(e) }
	if e = file.Close(); e != nil { t.Fatal(e) }
	stats.ElapsedMS = time.Since(start).Milliseconds()
	raw,e := json.MarshalIndent(stats,"","  ")
	if e != nil { t.Fatal(e) }
	if e = os.WriteFile(filepath.Join(out,"go-endurance.json"),append(raw,'\n'),0600); e != nil { t.Fatal(e) }
	t.Logf("TB10 GO ENDURANCE PASS shard=%d hands=%d matches=%d plays=%d commands=%d projections=%d fixtures=%d",shard,stats.Hands,stats.Matches,stats.Plays,stats.Commands,stats.Projections,stats.Fixtures)
}
