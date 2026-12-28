package tarabish

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func canonicalJSON(v any) []byte {
	b, e := json.Marshal(v)
	if e != nil {
		panic(e)
	}
	var normalized any
	if e = json.Unmarshal(b, &normalized); e != nil {
		panic(e)
	}
	b, e = json.Marshal(normalized)
	if e != nil {
		panic(e)
	}
	return b
}
func digest(v any) string { h := sha256.Sum256(canonicalJSON(v)); return hex.EncodeToString(h[:]) }
func assertJSON(t *testing.T, actual, expected any, label string) {
	t.Helper()
	if string(canonicalJSON(actual)) != string(canonicalJSON(expected)) {
		t.Fatalf("%s: actual %s expected %s", label, canonicalJSON(actual), canonicalJSON(expected))
	}
}

type corpusPrimitive struct {
	Op       string
	Args     json.RawMessage
	Expected json.RawMessage
}
type corpusStep struct {
	Actor   int
	Command json.RawMessage
	Error   *string
	Digest  string
}
type corpusScenario struct {
	ID            string
	Profile       Profile
	Dealer        int
	Deck          []string
	Scores        *[2]int
	InitialDigest string
	Steps         []corpusStep
}
type corpusReceipt struct {
	Assertions  int
	Primitives  int
	Scenarios   int
	Accepted    int
	Rejected    int
	Hands       int
	Matches     int
	Projections int
}
type corpusFile struct {
	Primitive []corpusPrimitive
	Scenarios []corpusScenario
	Receipt   corpusReceipt
}
type primitiveArgs struct {
	Card, Trump              string
	Cards, Hand, Trick, Deck []string
	Dealer, Passes, Caller   int
	Profile                  json.RawMessage
	Keys                     [4]*Key
	Totals                   [4]int
	Raw, Scores              [2]int
	Seed                     uint32
	N                        uint64
	Words                    []uint32
}

func errString(e error) any {
	if e == nil {
		return nil
	}
	return e.Error()
}
func primitiveValue(x corpusPrimitive) (any, error) {
	var a primitiveArgs
	if e := json.Unmarshal(x.Args, &a); e != nil {
		return nil, e
	}
	switch x.Op {
	case "deck":
		return Deck(), nil
	case "deal":
		return Deal(a.Deck, a.Dealer)
	case "rank":
		return Rank(a.Card, a.Trump), nil
	case "points":
		return Points(a.Card, a.Trump), nil
	case "winner":
		return WinnerOffset(a.Cards, a.Trump), nil
	case "legal":
		return LegalCards(a.Hand, a.Trick, a.Trump), nil
	case "runs":
		return Runs(a.Cards, a.Trump), nil
	case "contest":
		return Contest(a.Keys, a.Totals), nil
	case "passAllowed":
		p, e := ParseProfile(a.Profile)
		if e != nil {
			return nil, e
		}
		return PassAllowed(p, a.Scores, a.Dealer, a.Passes), nil
	case "bella":
		var in BellaInput
		if e := json.Unmarshal(x.Args, &in); e != nil {
			return nil, e
		}
		r, e := BellaCheck(in)
		return map[string]any{"award": r.Award, "error": errString(e)}, nil
	case "settle":
		return Settle(a.Raw, a.Caller)
	case "matchWinner":
		return MatchWinner(a.Scores), nil
	case "shuffle":
		return Shuffle(SeededWord(a.Seed))
	case "uniform":
		calls := 0
		n, e := Uniform(a.N, func() (uint32, error) {
			if calls >= len(a.Words) {
				return 0, fmt.Errorf("word exhaustion")
			}
			v := a.Words[calls]
			calls++
			return v, nil
		})
		return map[string]any{"value": n, "calls": calls}, e
	case "invalidProfile":
		_, e := ParseProfile(a.Profile)
		return errString(e), nil
	case "invalidDeck":
		_, e := NewMatch(DefaultProfile(), a.Dealer, a.Deck, "invalid")
		return errString(e), nil
	}
	return nil, fmt.Errorf("unknown primitive %s", x.Op)
}
func views(s State) []map[string]any {
	out := []map[string]any{}
	for a := -1; a < 4; a++ {
		out = append(out, Project(s, a))
	}
	return out
}
func checkConservation(t *testing.T, s State) {
	t.Helper()
	originalCards, live, played := []string{}, []string{}, []string{}
	var points [2]int
	for i, p := range s.Packets {
		originalCards = append(originalCards, p.Visible...)
		originalCards = append(originalCards, p.Kitty...)
		live = append(live, s.Hands[i]...)
		if s.Trump == nil {
			live = append(live, p.Kitty...)
		}
	}
	for _, tr := range s.CompletedTricks {
		if len(tr.Plays) != 4 {
			t.Fatal("incomplete archived trick")
		}
		n := 0
		for _, p := range tr.Plays {
			played = append(played, p.Card)
			n += Points(p.Card, *s.Trump)
		}
		if tr.Number == 9 {
			n += 10
		}
		if n != tr.Points {
			t.Fatal("trick point mismatch")
		}
		points[tr.Winner%2] += n
	}
	live = append(live, played...)
	if len(s.CurrentTrick) != 4 {
		for _, p := range s.CurrentTrick {
			live = append(live, p.Card)
		}
	}
	if !validDeck(originalCards) || !validDeck(live) {
		t.Fatal("card conservation failed")
	}
	captured := append(append([]string{}, s.Captured[0]...), s.Captured[1]...)
	assertJSON(t, sorted(captured), sorted(played), "captured cards")
	if points != s.TrickPoints {
		t.Fatal("captured points mismatch")
	}
	if s.LastBonus && len(s.CompletedTricks) != 9 {
		t.Fatal("early final-trick bonus")
	}
}
func TestTB03Parity(t *testing.T) {
	path := os.Getenv("TB03_CORPUS")
	if path == "" {
		t.Skip("generate shared corpus using node testdata/verify-tb03.mjs; frozen Go-only test still runs")
	}
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	var c corpusFile
	if e = json.Unmarshal(b, &c); e != nil {
		t.Fatal(e)
	}
	if len(c.Primitive) < 6000 || len(c.Scenarios) < 20 {
		t.Fatal("incomplete qualification corpus")
	}
	for i, x := range c.Primitive {
		a, e := primitiveValue(x)
		if e != nil {
			t.Fatalf("primitive %d %s: %v", i, x.Op, e)
		}
		assertJSON(t, a, x.Expected, fmt.Sprintf("primitive %d %s", i, x.Op))
	}
	var accepted, rejected, hands, matches, projections int
	aggregate := sha256.New()
	for _, sc := range c.Scenarios {
		s, e := NewMatch(sc.Profile, sc.Dealer, sc.Deck, sc.ID)
		if e != nil {
			t.Fatal(e)
		}
		if sc.Scores != nil {
			s.Scores = *sc.Scores
		}
		checkConservation(t, s)
		vw := views(s)
		projections += len(vw)
		actual := digest(map[string]any{"state": s, "views": vw})
		if actual != sc.InitialDigest {
			t.Fatalf("%s initial parity: got %s want %s", sc.ID, actual, sc.InitialDigest)
		}
		aggregate.Write([]byte(actual + "\n"))
		for i, st := range sc.Steps {
			before := digest(s)
			r := Apply(s, st.Command, st.Actor)
			if digest(s) != before {
				t.Fatalf("%s step %d mutated input", sc.ID, i)
			}
			assertJSON(t, r.Error, st.Error, fmt.Sprintf("%s step %d error", sc.ID, i))
			if r.Accepted != (st.Error == nil) {
				t.Fatal("acceptance mismatch")
			}
			if r.Accepted {
				accepted++
				if r.Version != s.Version+1 {
					t.Fatal("version mismatch")
				}
				for _, ev := range r.Events {
					if ev == "hand_settled" {
						hands++
					}
					if ev == "match_complete" {
						matches++
					}
				}
			} else {
				rejected++
				if digest(r.State) != before || len(r.Events) != 0 || len(r.EventIDs) != 0 || r.Version != s.Version {
					t.Fatal("non-atomic rejection")
				}
			}
			s = r.State
			checkConservation(t, s)
			vw = views(s)
			projections += len(vw)
			assertJSON(t, r.View, Project(s, st.Actor), "actor receipt projection")
			record := map[string]any{"result": r, "views": vw}
			actual = digest(record)
			if actual != st.Digest {
				if p := os.Getenv("TB03_GO_RECEIPT"); p != "" {
					_ = os.WriteFile(filepath.Join(filepath.Dir(p), "go-mismatch.json"), canonicalJSON(record), 0600)
				}
				t.Fatalf("%s step %d %s: parity got %s want %s", sc.ID, i, st.Command, actual, st.Digest)
			}
			aggregate.Write([]byte(actual + "\n"))
		}
	}
	got := corpusReceipt{c.Receipt.Assertions, len(c.Primitive), len(c.Scenarios), accepted, rejected, hands, matches, projections}
	assertJSON(t, got, c.Receipt, "qualification counts")
	report := map[string]any{"primitives": got.Primitives, "scenarios": got.Scenarios, "accepted": accepted, "rejected": rejected, "hands": hands, "matches": matches, "projections": projections, "traceSha256": hex.EncodeToString(aggregate.Sum(nil))}
	t.Logf("TB-03 actual-engine parity: %s", canonicalJSON(report))
	if p := os.Getenv("TB03_GO_RECEIPT"); p != "" {
		b, e := json.MarshalIndent(report, "", "  ")
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(p, append(b, '\n'), 0600); e != nil {
			t.Fatal(e)
		}
	}
}
func TestTB03FrozenHands(t *testing.T) {
	type fixturePlay struct {
		Seat        int
		Card        string
		AnnounceRun *bool
		Runs        [][]string
		Bella       *bool
	}
	type fixtureTrick struct {
		Number, Lead, Winner, Points int
		Plays                        []fixturePlay
	}
	type fixtureHand struct {
		ID         string
		Dealer     int
		Trump      string
		CallerSeat int
		Tricks     []fixtureTrick
		Expected   struct {
			TrickPoints, Runs, Bella, Raw, Award [2]int
			Outcome                              string
			NextDealer                           int
		}
	}
	var v struct {
		Profile   Profile
		Deck      []string
		FullHands []fixtureHand
	}
	b, e := os.ReadFile("testdata/tb02-vectors.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &v); e != nil {
		t.Fatal(e)
	}
	if len(v.FullHands) != 2 {
		t.Fatal("missing frozen fixtures")
	}
	for _, h := range v.FullHands {
		t.Run(h.ID, func(t *testing.T) {
			s, e := NewMatch(v.Profile, h.Dealer, v.Deck, h.ID)
			if e != nil {
				t.Fatal(e)
			}
			action := func(typ string, payload map[string]any, actor int) {
				t.Helper()
				cmd := map[string]any{"rulesVersion": RulesVersion, "matchId": s.MatchID, "commandId": fmt.Sprintf("c%d", s.Version), "expectedVersion": s.Version, "type": typ, "payload": payload}
				b, _ := json.Marshal(cmd)
				r := Apply(s, b, actor)
				if !r.Accepted {
					t.Fatalf("%s: %v", typ, *r.Error)
				}
				s = r.State
				checkConservation(t, s)
			}
			action("call", map[string]any{"suit": h.Trump}, h.CallerSeat)
			for _, tr := range h.Tricks {
				for _, p := range tr.Plays {
					payload := map[string]any{"card": p.Card}
					if p.AnnounceRun != nil {
						payload["announceRun"] = *p.AnnounceRun
					}
					if p.Runs != nil {
						payload["runs"] = p.Runs
					}
					if p.Bella != nil {
						payload["bella"] = *p.Bella
					}
					action("play", payload, p.Seat)
				}
				actual := s.CompletedTricks[len(s.CompletedTricks)-1]
				if actual.Winner != tr.Winner || actual.Points != tr.Points || actual.Lead != tr.Lead {
					t.Fatal("frozen trick mismatch")
				}
				action("advance_trick", map[string]any{}, -1)
			}
			if s.TrickPoints != h.Expected.TrickPoints || s.RunAward != h.Expected.Runs || s.BellaAward != h.Expected.Bella || s.LastHandResult.Raw != h.Expected.Raw || s.LastHandResult.Award != h.Expected.Award || s.LastHandResult.Outcome != h.Expected.Outcome {
				t.Fatal("frozen settlement mismatch")
			}
			action("advance_hand", map[string]any{"deck": v.Deck}, -1)
			if s.Dealer != h.Expected.NextDealer {
				t.Fatal("dealer rotation")
			}
		})
	}
}
func TestTB03SecureEntropy(t *testing.T) {
	d, deck, e := SecureDeal()
	if e != nil || !seat(d) || !validDeck(deck) {
		t.Fatalf("secure deal: %v", e)
	}
	_, e = Shuffle(func() (uint32, error) { return 0, fmt.Errorf("entropy failure") })
	if e == nil {
		t.Fatal("entropy failure concealed")
	}
	a, e := Shuffle(SeededWord(0))
	if e != nil {
		t.Fatal(e)
	}
	b, e := Shuffle(SeededWord(0))
	if e != nil {
		t.Fatal(e)
	}
	assertJSON(t, a, b, "seed reproducibility")
}
