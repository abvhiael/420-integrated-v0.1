// Package tarabish implements the deterministic Cape Breton v1 rules.
// Transport authentication, command-id receipts, clocks and persistence are host concerns.
package tarabish

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
)

const RulesVersion = "tarabish-cb-v1"

var suits = []string{"C", "D", "H", "S"}
var ranks = []string{"6", "7", "8", "9", "10", "J", "Q", "K", "A"}
var trumpRanks = []string{"J", "9", "A", "10", "K", "Q", "8", "7", "6"}
var plainRanks = []string{"A", "10", "K", "Q", "J", "9", "8", "7", "6"}
var plainPoints = map[string]int{"A": 11, "10": 10, "K": 4, "Q": 3, "J": 2, "9": 0, "8": 0, "7": 0, "6": 0}

func Deck() []string {
	out := []string{}
	for _, s := range suits {
		for _, r := range ranks {
			out = append(out, s+r)
		}
	}
	return out
}
func index(a []string, s string) int {
	for i, v := range a {
		if v == s {
			return i
		}
	}
	return -1
}
func has(a []string, s string) bool { return index(a, s) >= 0 }
func seat(a int) bool               { return a >= 0 && a < 4 }
func ptr(v int) *int                { return &v }
func strptr(v string) *string       { return &v }
func validDeck(d []string) bool {
	if len(d) != 36 {
		return false
	}
	seen := map[string]bool{}
	all := Deck()
	for _, c := range d {
		if !has(all, c) || seen[c] {
			return false
		}
		seen[c] = true
	}
	return true
}
func sorted(a []string) []string {
	out := append([]string{}, a...)
	d := Deck()
	sort.Slice(out, func(i, j int) bool { return index(d, out[i]) < index(d, out[j]) })
	return out
}
func clone[T any](v T) T {
	b, e := json.Marshal(v)
	if e != nil {
		panic(e)
	}
	var out T
	if e = json.Unmarshal(b, &out); e != nil {
		panic(e)
	}
	return out
}
func equal(a, b any) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return string(x) == string(y)
}
func errCode(s string) error { return errors.New(s) }

type Profile struct {
	ID              string `json:"id"`
	ForcedDealer    bool   `json:"forcedDealer"`
	ForceAbove400   bool   `json:"forceAbove400"`
	AllowFirstBella bool   `json:"allowFirstBella"`
	Target          int    `json:"target"`
}

func DefaultProfile() Profile { return Profile{RulesVersion, true, false, false, 500} }
func ParseProfile(b []byte) (Profile, error) {
	p := DefaultProfile()
	var obj map[string]json.RawMessage
	if json.Unmarshal(b, &obj) != nil || obj == nil {
		return p, errCode("INVALID_COMMAND")
	}
	for k, v := range obj {
		if string(v) == "null" {
			return p, errCode("INVALID_COMMAND")
		}
		var e error
		switch k {
		case "id":
			e = json.Unmarshal(v, &p.ID)
		case "forcedDealer":
			e = json.Unmarshal(v, &p.ForcedDealer)
		case "forceAbove400":
			e = json.Unmarshal(v, &p.ForceAbove400)
		case "allowFirstBella":
			e = json.Unmarshal(v, &p.AllowFirstBella)
		case "target":
			e = json.Unmarshal(v, &p.Target)
		default:
			return p, errCode("INVALID_COMMAND")
		}
		if e != nil {
			return p, errCode("INVALID_COMMAND")
		}
	}
	if p.ID != RulesVersion || p.Target != 500 {
		return p, errCode("INVALID_COMMAND")
	}
	return p, nil
}

// Word must be trusted for production. SeededWord is for fixtures only.
type Word func() (uint32, error)

func Uniform(n uint64, word Word) (uint32, error) {
	if n == 0 || n > 1<<32 {
		return 0, errCode("INVALID_COMMAND")
	}
	lim := (uint64(1) << 32) / n * n
	for {
		x, e := word()
		if e != nil {
			return 0, e
		}
		if uint64(x) < lim {
			return uint32(uint64(x) % n), nil
		}
	}
}
func CryptoWord() (uint32, error) {
	var b [4]byte
	_, e := rand.Read(b[:])
	return binary.LittleEndian.Uint32(b[:]), e
}
func SeededWord(seed uint32) Word {
	if seed == 0 {
		seed = 0x6d2b79f5
	}
	return func() (uint32, error) { seed ^= seed << 13; seed ^= seed >> 17; seed ^= seed << 5; return seed, nil }
}
func Shuffle(word Word) ([]string, error) {
	if word == nil {
		word = CryptoWord
	}
	d := Deck()
	for i := len(d) - 1; i > 0; i-- {
		j, e := Uniform(uint64(i+1), word)
		if e != nil {
			return nil, e
		}
		d[i], d[int(j)] = d[int(j)], d[i]
	}
	return d, nil
}
func SecureDeal() (int, []string, error) {
	a, e := Uniform(4, CryptoWord)
	if e != nil {
		return 0, nil, e
	}
	d, e := Shuffle(CryptoWord)
	return int(a), d, e
}
func Rank(c, t string) int {
	if len(c) < 2 {
		return -1
	}
	if c[:1] == t {
		return index(trumpRanks, c[1:])
	}
	return index(plainRanks, c[1:])
}
func Points(c, t string) int {
	if len(c) < 2 {
		return 0
	}
	if c[:1] == t {
		if c[1:] == "J" {
			return 20
		}
		if c[1:] == "9" {
			return 14
		}
	}
	return plainPoints[c[1:]]
}

type Packet struct {
	Seat    int      `json:"seat"`
	Visible []string `json:"visible"`
	Kitty   []string `json:"kitty"`
}

func Deal(d []string, dealer int) ([4]Packet, error) {
	var out [4]Packet
	if !validDeck(d) || !seat(dealer) {
		return out, errCode("INVALID_COMMAND")
	}
	for i := range out {
		out[i] = Packet{i, []string{}, []string{}}
	}
	pos := 0
	for r := 0; r < 3; r++ {
		for j := 1; j <= 4; j++ {
			a := (dealer + j) % 4
			if r == 2 {
				out[a].Kitty = append(out[a].Kitty, d[pos:pos+3]...)
			} else {
				out[a].Visible = append(out[a].Visible, d[pos:pos+3]...)
			}
			pos += 3
		}
	}
	return out, nil
}
func LegalCards(hand, trick []string, t string) []string {
	if len(trick) == 0 {
		return sorted(hand)
	}
	lead := trick[0][:1]
	follow, ts := []string{}, []string{}
	for _, c := range hand {
		if c[:1] == lead {
			follow = append(follow, c)
		}
		if c[:1] == t {
			ts = append(ts, c)
		}
	}
	choices := hand
	if len(follow) > 0 {
		choices = follow
	} else if len(ts) > 0 {
		choices = ts
	}
	allTrump := len(choices) > 0
	for _, c := range choices {
		if c[:1] != t {
			allTrump = false
		}
	}
	if allTrump {
		best := 99
		for _, c := range trick {
			if c[:1] == t && Rank(c, t) < best {
				best = Rank(c, t)
			}
		}
		higher := []string{}
		for _, c := range choices {
			if Rank(c, t) < best {
				higher = append(higher, c)
			}
		}
		if len(higher) > 0 {
			choices = higher
		}
	}
	return sorted(choices)
}
func WinnerOffset(cards []string, t string) int {
	if len(cards) == 0 {
		return -1
	}
	s := cards[0][:1]
	for _, c := range cards {
		if c[:1] == t {
			s = t
		}
	}
	w := -1
	for i, c := range cards {
		if c[:1] == s && (w < 0 || Rank(c, t) < Rank(cards[w], t)) {
			w = i
		}
	}
	return w
}

type Key [3]int
type Run struct {
	Cards  []string `json:"cards"`
	Points int      `json:"points"`
	Key    Key      `json:"key"`
}

func Runs(cards []string, t string) []Run {
	out := []Run{}
	for _, s := range suits {
		seq := []string{}
		flush := func() {
			if len(seq) >= 3 {
				n := 50
				if len(seq) == 3 {
					n = 20
				}
				tr := 0
				if s == t {
					tr = 1
				}
				out = append(out, Run{seq, n, Key{n, index(ranks, seq[len(seq)-1][1:]), tr}})
			}
			seq = []string{}
		}
		for _, r := range ranks {
			if has(cards, s+r) {
				seq = append(seq, s+r)
			} else {
				flush()
			}
		}
		flush()
	}
	return out
}
func CompareKey(a, b Key) int {
	for i := 0; i < 3; i++ {
		if a[i] > b[i] {
			return 1
		}
		if a[i] < b[i] {
			return -1
		}
	}
	return 0
}

type ContestResult struct {
	Winner *int   `json:"winner"`
	Award  [2]int `json:"award"`
}

func Contest(keys [4]*Key, totals [4]int) ContestResult {
	var best *Key
	ws := []int{}
	for i, k := range keys {
		if k == nil {
			continue
		}
		c := 1
		if best != nil {
			c = CompareKey(*k, *best)
		}
		if c > 0 {
			best = k
			ws = []int{i}
		} else if c == 0 {
			ws = append(ws, i)
		}
	}
	out := ContestResult{}
	if len(ws) == 1 {
		out.Winner = ptr(ws[0])
		out.Award[ws[0]%2] = totals[ws[0]]
	}
	return out
}

type Settlement struct {
	Award   [2]int `json:"award"`
	Outcome string `json:"outcome"`
}

func Settle(raw [2]int, caller int) (Settlement, error) {
	var r Settlement
	if caller < 0 || caller > 1 || raw[0] < 0 || raw[1] < 0 || raw[0]+raw[1] < 162 || raw[0]+raw[1] > 282 {
		return r, errCode("INVALID_COMMAND")
	}
	o := 1 - caller
	if raw[caller] > raw[o] {
		return Settlement{raw, "made"}, nil
	}
	if raw[caller] == raw[o] {
		r.Award[o] = raw[o]
		r.Outcome = "half-bate"
	} else {
		r.Award[o] = raw[0] + raw[1]
		r.Outcome = "bate"
	}
	return r, nil
}
func MatchWinner(scores [2]int) *int {
	if scores[0] >= 500 || scores[1] >= 500 {
		if scores[0] > scores[1] {
			return ptr(0)
		}
		if scores[1] > scores[0] {
			return ptr(1)
		}
	}
	return nil
}
func PassAllowed(p Profile, scores [2]int, dealer, passes int) bool {
	a := (dealer + 1 + passes) % 4
	if p.ForcedDealer && passes == 3 {
		return false
	}
	if p.ForceAbove400 {
		f := -1
		if scores[0] > 400 && scores[0] > scores[1] {
			f = 0
		}
		if scores[1] > 400 && scores[1] > scores[0] {
			f = 1
		}
		if f >= 0 && a%2 == f {
			for i := passes + 1; i < 4; i++ {
				if ((dealer+1+i)%4)%2 == f {
					return true
				}
			}
			return false
		}
	}
	return true
}

type BellaInput struct {
	Original        []string   `json:"original"`
	Played          []string   `json:"played"`
	Card            string     `json:"card"`
	ClaimedRuns     [][]string `json:"claimedRuns"`
	Claim           bool       `json:"claim"`
	AllowFirstBella bool       `json:"allowFirstBella"`
	PriorAward      bool       `json:"priorAward"`
	Trump           string     `json:"trump"`
}
type BellaResult struct {
	Award   int      `json:"award"`
	Exposed []string `json:"exposed"`
}

func BellaCheck(in BellaInput) (BellaResult, error) {
	out := BellaResult{0, []string{}}
	if !in.Claim {
		return out, nil
	}
	k, q := in.Trump+"K", in.Trump+"Q"
	held := has(in.Original, k) && has(in.Original, q)
	bell := in.Card == k || in.Card == q
	second := (in.Card == k && has(in.Played, q)) || (in.Card == q && has(in.Played, k))
	both := has(in.Played, k) && has(in.Played, q)
	var run []string
	for _, r := range in.ClaimedRuns {
		if has(r, k) && has(r, q) {
			run = r
			break
		}
	}
	if !held || in.PriorAward || !(second || (run != nil && !both) || (in.AllowFirstBella && bell)) {
		return out, errCode("INVALID_DECLARATION")
	}
	out.Award = 20
	if run != nil && !both {
		out.Exposed = append([]string{}, run...)
	}
	return out, nil
}

type Bid struct {
	Seat int     `json:"seat"`
	Type string  `json:"type"`
	Suit *string `json:"suit"`
}
type Play struct {
	Seat int    `json:"seat"`
	Card string `json:"card"`
}
type Trick struct {
	Number int    `json:"number"`
	Lead   int    `json:"lead"`
	Plays  []Play `json:"plays"`
	Winner int    `json:"winner"`
	Points int    `json:"points"`
}
type Exposure struct {
	Seat  int      `json:"seat"`
	Cards []string `json:"cards"`
}
type HandResult struct {
	HandNumber int    `json:"handNumber"`
	Raw        [2]int `json:"raw"`
	Award      [2]int `json:"award"`
	Outcome    string `json:"outcome"`
	CallerTeam int    `json:"callerTeam"`
}
type HandHistory struct {
	HandNumber   int        `json:"handNumber"`
	Dealer       int        `json:"dealer"`
	Packets      [4]Packet  `json:"packets"`
	Bids         []Bid      `json:"bids"`
	Trump        *string    `json:"trump"`
	CallerSeat   *int       `json:"callerSeat"`
	Tricks       []Trick    `json:"tricks"`
	Claims       [4][]Run   `json:"claims"`
	RunWinner    *int       `json:"runWinner"`
	RunAward     [2]int     `json:"runAward"`
	BellaAward   [2]int     `json:"bellaAward"`
	BellaExposed []Exposure `json:"bellaExposed"`
	Outcome      string     `json:"outcome"`
	Scores       [2]int     `json:"scores"`
}
type State struct {
	Profile         Profile       `json:"profile"`
	MatchID         string        `json:"matchId"`
	Version         int           `json:"version"`
	HandNumber      int           `json:"handNumber"`
	Phase           string        `json:"phase"`
	Dealer          int           `json:"dealer"`
	ActiveSeat      *int          `json:"activeSeat"`
	Scores          [2]int        `json:"scores"`
	CallerSeat      *int          `json:"callerSeat"`
	CallerTeam      *int          `json:"callerTeam"`
	Trump           *string       `json:"trump"`
	Packets         [4]Packet     `json:"packets"`
	Hands           [4][]string   `json:"hands"`
	Bids            []Bid         `json:"bids"`
	LeadSeat        int           `json:"leadSeat"`
	TrickNumber     int           `json:"trickNumber"`
	CurrentTrick    []Play        `json:"currentTrick"`
	CompletedTricks []Trick       `json:"completedTricks"`
	Captured        [2][]string   `json:"captured"`
	TrickPoints     [2]int        `json:"trickPoints"`
	Announced       [4]bool       `json:"announced"`
	Revealed        [4]bool       `json:"revealed"`
	Claims          [4][]Run      `json:"claims"`
	RunResolved     bool          `json:"runResolved"`
	RunWinner       *int          `json:"runWinner"`
	RunAward        [2]int        `json:"runAward"`
	BellaAward      [2]int        `json:"bellaAward"`
	BellaDeclared   [4]bool       `json:"bellaDeclared"`
	BellaExposed    []Exposure    `json:"bellaExposed"`
	LastBonus       bool          `json:"lastBonus"`
	LastHandResult  *HandResult   `json:"lastHandResult"`
	WinnerTeam      *int          `json:"winnerTeam"`
	History         []HandHistory `json:"history"`
	AbandonReason   *string       `json:"abandonReason"`
}

func newHand(p Profile, dealer int, d []string, id string, scores [2]int, hand, version int, history []HandHistory, last *HandResult) (State, error) {
	packets, e := Deal(d, dealer)
	if e != nil {
		return State{}, e
	}
	a := (dealer + 1) % 4
	s := State{Profile: p, MatchID: id, Version: version, HandNumber: hand, Phase: "bidding", Dealer: dealer, ActiveSeat: ptr(a), Scores: scores, Packets: packets, Bids: []Bid{}, LeadSeat: a, TrickNumber: 1, CurrentTrick: []Play{}, CompletedTricks: []Trick{}, Captured: [2][]string{{}, {}}, BellaExposed: []Exposure{}, History: clone(history), LastHandResult: clone(last)}
	for i := 0; i < 4; i++ {
		s.Hands[i] = append([]string{}, packets[i].Visible...)
		s.Claims[i] = []Run{}
	}
	return s, nil
}
func NewMatch(p Profile, dealer int, d []string, id string) (State, error) {
	if p.ID != RulesVersion || p.Target != 500 || len(id) == 0 || len(id) > 128 {
		return State{}, errCode("INVALID_COMMAND")
	}
	return newHand(p, dealer, d, id, [2]int{}, 1, 0, []HandHistory{}, nil)
}
func original(s State, a int) []string {
	return append(append([]string{}, s.Packets[a].Visible...), s.Packets[a].Kitty...)
}
func played(s State, a int) []string {
	out := []string{}
	for _, t := range s.CompletedTricks {
		for _, p := range t.Plays {
			if p.Seat == a {
				out = append(out, p.Card)
			}
		}
	}
	if len(s.CurrentTrick) != 4 {
		for _, p := range s.CurrentTrick {
			if p.Seat == a {
				out = append(out, p.Card)
			}
		}
	}
	return out
}
func cards(ps []Play) []string {
	out := []string{}
	for _, p := range ps {
		out = append(out, p.Card)
	}
	return out
}

type Actions struct {
	Pass           bool     `json:"pass"`
	Call           []string `json:"call"`
	Cards          []string `json:"cards"`
	AnnounceRun    bool     `json:"announceRun"`
	RunClaims      []Run    `json:"runClaims"`
	BellaCards     []string `json:"bellaCards"`
	BellaRunClaims []Run    `json:"bellaRunClaims"`
}

func LegalActions(s State, a int) Actions {
	out := Actions{false, []string{}, []string{}, false, []Run{}, []string{}, []Run{}}
	if !seat(a) || s.ActiveSeat == nil || *s.ActiveSeat != a {
		return out
	}
	if s.Phase == "bidding" {
		out.Pass = PassAllowed(s.Profile, s.Scores, s.Dealer, len(s.Bids))
		out.Call = append([]string{}, suits...)
	}
	if s.Phase == "playing" {
		t := *s.Trump
		out.Cards = LegalCards(s.Hands[a], cards(s.CurrentTrick), t)
		orig, pl := original(s, a), played(s, a)
		found := Runs(orig, t)
		out.AnnounceRun = s.TrickNumber == 1 && len(found) > 0
		if s.TrickNumber == 2 && s.Announced[a] {
			out.RunClaims = found
		}
		if !s.BellaDeclared[a] {
			for _, c := range out.Cards {
				r, e := BellaCheck(BellaInput{Original: orig, Played: pl, Card: c, Claim: true, AllowFirstBella: s.Profile.AllowFirstBella, Trump: t})
				if e == nil && r.Award > 0 {
					out.BellaCards = append(out.BellaCards, c)
				}
			}
			if !(has(pl, t+"K") && has(pl, t+"Q")) {
				for _, r := range out.RunClaims {
					if has(r.Cards, t+"K") && has(r.Cards, t+"Q") {
						out.BellaRunClaims = append(out.BellaRunClaims, r)
					}
				}
			}
		}
	}
	return out
}
func Project(s State, a int) map[string]any {
	participant := seat(a)
	ownCards, ownKitty := []string{}, []string{}
	if participant {
		ownCards = s.Hands[a]
		if s.Trump != nil {
			ownKitty = s.Packets[a].Kitty
		}
	}
	var last *Trick
	if len(s.CompletedTricks) > 0 {
		last = &s.CompletedTricks[len(s.CompletedTricks)-1]
	}
	var counts [4]int
	for i, h := range s.Hands {
		counts[i] = len(h)
	}
	winning := []Run{}
	if s.RunWinner != nil {
		winning = s.Claims[*s.RunWinner]
	}
	var completed any
	if participant && (s.Phase == "hand_complete" || s.Phase == "match_complete") {
		completed = map[string]any{"packets": s.Packets, "tricks": s.CompletedTricks, "claims": s.Claims}
	}
	return clone(map[string]any{"profile": s.Profile, "matchId": s.MatchID, "version": s.Version, "handNumber": s.HandNumber, "phase": s.Phase, "dealer": s.Dealer, "activeSeat": s.ActiveSeat, "scores": s.Scores, "callerSeat": s.CallerSeat, "callerTeam": s.CallerTeam, "trump": s.Trump, "bids": s.Bids, "leadSeat": s.LeadSeat, "trickNumber": s.TrickNumber, "currentTrick": s.CurrentTrick, "lastTrick": last, "handCounts": counts, "ownCards": ownCards, "ownKitty": ownKitty, "announced": s.Announced, "runResolved": s.RunResolved, "runWinner": s.RunWinner, "runAward": s.RunAward, "winningRuns": winning, "bellaAward": s.BellaAward, "bellaExposed": s.BellaExposed, "trickPoints": s.TrickPoints, "lastHandResult": s.LastHandResult, "winnerTeam": s.WinnerTeam, "legal": LegalActions(s, a), "completedDeal": completed})
}

type Command struct {
	RulesVersion    string                     `json:"rulesVersion"`
	MatchID         string                     `json:"matchId"`
	CommandID       string                     `json:"commandId"`
	ExpectedVersion int                        `json:"expectedVersion"`
	Type            string                     `json:"type"`
	Payload         map[string]json.RawMessage `json:"payload"`
}

var required = map[string][]string{"pass": {}, "call": {"suit"}, "play": {"card"}, "advance_trick": {}, "advance_hand": {"deck"}, "abandon": {"reason"}}

func parseCommand(s State, raw []byte) (Command, error) {
	var c Command
	var obj map[string]json.RawMessage
	if json.Unmarshal(raw, &obj) != nil || len(obj) != 6 {
		return c, errCode("INVALID_COMMAND")
	}
	for _, k := range []string{"rulesVersion", "matchId", "commandId", "expectedVersion", "type", "payload"} {
		if v, ok := obj[k]; !ok || string(v) == "null" {
			return c, errCode("INVALID_COMMAND")
		}
	}
	if json.Unmarshal(raw, &c) != nil || c.RulesVersion != RulesVersion || c.MatchID != s.MatchID || len(c.CommandID) == 0 || len(c.CommandID) > 128 || c.ExpectedVersion < 0 || int64(c.ExpectedVersion) > 9007199254740991 || c.Payload == nil {
		return c, errCode("INVALID_COMMAND")
	}
	if _, ok := required[c.Type]; !ok {
		return c, errCode("INVALID_COMMAND")
	}
	return c, nil
}
func validPayload(c Command) bool {
	allowed := map[string]bool{}
	for _, k := range required[c.Type] {
		allowed[k] = true
		if _, ok := c.Payload[k]; !ok {
			return false
		}
	}
	if c.Type == "play" {
		for _, k := range []string{"announceRun", "runs", "bella"} {
			allowed[k] = true
		}
	}
	for k := range c.Payload {
		if !allowed[k] {
			return false
		}
	}
	return true
}
func field[T any](p map[string]json.RawMessage, k string) (T, bool) {
	var v T
	r, ok := p[k]
	if !ok || string(r) == "null" || json.Unmarshal(r, &v) != nil {
		return v, false
	}
	return v, true
}
func resolveRuns(s *State) {
	var keys [4]*Key
	var totals [4]int
	for i, rs := range s.Claims {
		for _, r := range rs {
			totals[i] += r.Points
			if keys[i] == nil || CompareKey(r.Key, *keys[i]) > 0 {
				k := r.Key
				keys[i] = &k
			}
		}
	}
	r := Contest(keys, totals)
	s.RunWinner = r.Winner
	s.RunAward = r.Award
	s.RunResolved = true
}
func archiveHand(s *State, outcome string) {
	s.History = append(s.History, clone(HandHistory{s.HandNumber, s.Dealer, s.Packets, s.Bids, s.Trump, s.CallerSeat, s.CompletedTricks, s.Claims, s.RunWinner, s.RunAward, s.BellaAward, s.BellaExposed, outcome, s.Scores}))
}
func step(s *State, c Command, a int, emit func(string)) error {
	t, p := c.Type, c.Payload
	switch t {
	case "pass", "call":
		if s.Phase != "bidding" {
			return errCode("WRONG_PHASE")
		}
		if s.ActiveSeat == nil || *s.ActiveSeat != a {
			return errCode("WRONG_TURN")
		}
		if !validPayload(c) {
			return errCode("INVALID_COMMAND")
		}
		if t == "pass" {
			if !PassAllowed(s.Profile, s.Scores, s.Dealer, len(s.Bids)) {
				return errCode("FORCED_CALL")
			}
			s.Bids = append(s.Bids, Bid{a, t, nil})
			emit("pass")
			if len(s.Bids) == 4 {
				s.Phase = "redeal_pending"
				s.ActiveSeat = nil
				archiveHand(s, "redeal")
			} else {
				s.ActiveSeat = ptr((a + 1) % 4)
			}
			return nil
		}
		suit, ok := field[string](p, "suit")
		if !ok || !has(suits, suit) {
			return errCode("INVALID_COMMAND")
		}
		s.Bids = append(s.Bids, Bid{a, t, strptr(suit)})
		s.CallerSeat = ptr(a)
		s.CallerTeam = ptr(a % 2)
		s.Trump = strptr(suit)
		for i := range s.Hands {
			s.Hands[i] = original(*s, i)
		}
		s.Phase = "playing"
		s.ActiveSeat = ptr(s.LeadSeat)
		emit("call")
		return nil
	case "play":
		if s.Phase != "playing" {
			return errCode("WRONG_PHASE")
		}
		if s.ActiveSeat == nil || *s.ActiveSeat != a {
			return errCode("WRONG_TURN")
		}
		if !validPayload(c) {
			return errCode("INVALID_COMMAND")
		}
		card, ok := field[string](p, "card")
		if !ok || !has(Deck(), card) || !has(s.Hands[a], card) {
			return errCode("INVALID_CARD")
		}
		tr := *s.Trump
		if !has(LegalCards(s.Hands[a], cards(s.CurrentTrick), tr), card) {
			return errCode("ILLEGAL_MOVE")
		}
		orig, pl := original(*s, a), played(*s, a)
		announced := false
		claims := []Run{}
		if _, exists := p["announceRun"]; exists {
			var valid bool
			announced, valid = field[bool](p, "announceRun")
			if s.TrickNumber != 1 || !valid || (announced && len(Runs(orig, tr)) == 0) {
				return errCode("INVALID_DECLARATION")
			}
		}
		if _, exists := p["runs"]; exists {
			rs, valid := field[[][]string](p, "runs")
			if s.TrickNumber != 2 || !s.Announced[a] || !valid || rs == nil {
				return errCode("INVALID_DECLARATION")
			}
			available := Runs(orig, tr)
			selected := map[int]bool{}
			for _, r := range rs {
				i := -1
				for j, x := range available {
					if equal(x.Cards, r) {
						i = j
						break
					}
				}
				if i < 0 || selected[i] {
					return errCode("INVALID_DECLARATION")
				}
				selected[i] = true
			}
			for i, x := range available {
				if selected[i] {
					claims = append(claims, x)
				}
			}
		}
		claim := false
		if _, exists := p["bella"]; exists {
			var valid bool
			claim, valid = field[bool](p, "bella")
			if !valid {
				return errCode("INVALID_DECLARATION")
			}
		}
		claimed := [][]string{}
		for _, r := range claims {
			claimed = append(claimed, r.Cards)
		}
		bella, e := BellaCheck(BellaInput{orig, pl, card, claimed, claim, s.Profile.AllowFirstBella, s.BellaDeclared[a], tr})
		if e != nil {
			return e
		}
		hand := []string{}
		for _, x := range s.Hands[a] {
			if x != card {
				hand = append(hand, x)
			}
		}
		s.Hands[a] = hand
		s.CurrentTrick = append(s.CurrentTrick, Play{a, card})
		emit("card_played")
		if s.TrickNumber == 1 {
			s.Announced[a] = announced
			if announced {
				emit("run_announced")
			}
		}
		if s.TrickNumber == 2 {
			s.Revealed[a] = true
			s.Claims[a] = claims
			if len(claims) > 0 {
				emit("run_sealed")
			}
		}
		if bella.Award > 0 {
			s.BellaDeclared[a] = true
			s.BellaAward[a%2] += 20
			if len(bella.Exposed) > 0 {
				s.BellaExposed = append(s.BellaExposed, Exposure{a, bella.Exposed})
			}
			emit("bella")
		}
		if len(s.CurrentTrick) == 4 {
			cs := cards(s.CurrentTrick)
			w := s.CurrentTrick[WinnerOffset(cs, tr)].Seat
			n := 0
			for _, c := range cs {
				n += Points(c, tr)
			}
			if s.TrickNumber == 9 {
				if s.LastBonus {
					return errCode("INVALID_COMMAND")
				}
				s.LastBonus = true
				n += 10
			}
			s.TrickPoints[w%2] += n
			s.Captured[w%2] = append(s.Captured[w%2], cs...)
			s.CompletedTricks = append(s.CompletedTricks, Trick{s.TrickNumber, s.LeadSeat, clone(s.CurrentTrick), w, n})
			if s.TrickNumber == 2 {
				resolveRuns(s)
				emit("run_resolved")
			}
			s.Phase = "trick_complete"
			s.ActiveSeat = nil
			emit("trick_complete")
		} else {
			s.ActiveSeat = ptr((a + 1) % 4)
		}
		return nil
	case "advance_trick":
		if s.Phase != "trick_complete" {
			return errCode("WRONG_PHASE")
		}
		if !validPayload(c) {
			return errCode("INVALID_COMMAND")
		}
		if s.TrickNumber < 9 {
			s.LeadSeat = s.CompletedTricks[len(s.CompletedTricks)-1].Winner
			s.TrickNumber++
			s.CurrentTrick = []Play{}
			s.Phase = "playing"
			s.ActiveSeat = ptr(s.LeadSeat)
			emit("advance_trick")
		} else {
			if !s.LastBonus || s.TrickPoints[0]+s.TrickPoints[1] != 162 || !s.RunResolved {
				return errCode("INVALID_COMMAND")
			}
			var raw [2]int
			for i := range raw {
				raw[i] = s.TrickPoints[i] + s.RunAward[i] + s.BellaAward[i]
			}
			r, e := Settle(raw, *s.CallerTeam)
			if e != nil {
				return e
			}
			for i := range s.Scores {
				s.Scores[i] += r.Award[i]
			}
			s.LastHandResult = &HandResult{s.HandNumber, raw, r.Award, r.Outcome, *s.CallerTeam}
			s.WinnerTeam = MatchWinner(s.Scores)
			s.Phase = "hand_complete"
			if s.WinnerTeam != nil {
				s.Phase = "match_complete"
			}
			archiveHand(s, r.Outcome)
			emit("hand_settled")
			if s.WinnerTeam != nil {
				emit("match_complete")
			}
		}
		return nil
	case "advance_hand":
		if s.Phase != "hand_complete" && s.Phase != "redeal_pending" {
			return errCode("WRONG_PHASE")
		}
		if !validPayload(c) {
			return errCode("INVALID_COMMAND")
		}
		d, ok := field[[]string](p, "deck")
		if !ok {
			return errCode("INVALID_COMMAND")
		}
		next, e := newHand(s.Profile, (s.Dealer+1)%4, d, s.MatchID, s.Scores, s.HandNumber+1, s.Version, s.History, s.LastHandResult)
		if e != nil {
			return e
		}
		*s = next
		emit("new_hand")
		return nil
	case "abandon":
		if !validPayload(c) {
			return errCode("INVALID_COMMAND")
		}
		reason, ok := field[string](p, "reason")
		if !ok || strings.TrimSpace(reason) == "" || len(reason) > 128 {
			return errCode("INVALID_COMMAND")
		}
		s.Phase = "abandoned"
		s.ActiveSeat = nil
		s.AbandonReason = strptr(reason)
		emit("abandoned")
		return nil
	}
	return errCode("INVALID_COMMAND")
}

type Result struct {
	State    State          `json:"state"`
	Accepted bool           `json:"accepted"`
	Version  int            `json:"version"`
	EventIDs []string       `json:"eventIds"`
	Events   []string       `json:"events"`
	View     map[string]any `json:"view"`
	Error    *string        `json:"error"`
}

// Apply never mutates its input; actor -1 is the trusted host, 0..3 a trusted seat.
func Apply(state State, raw []byte, actor int) Result {
	reject := func(e error) Result {
		return Result{clone(state), false, state.Version, []string{}, []string{}, Project(state, actor), strptr(e.Error())}
	}
	c, e := parseCommand(state, raw)
	if e != nil {
		return reject(e)
	}
	host := c.Type == "advance_trick" || c.Type == "advance_hand" || c.Type == "abandon"
	if (host && actor != -1) || (!host && !seat(actor)) {
		return reject(errCode("UNAUTHORIZED"))
	}
	if c.ExpectedVersion != state.Version {
		return reject(errCode("STALE_VERSION"))
	}
	if state.Phase == "match_complete" || state.Phase == "abandoned" {
		return reject(errCode("TERMINAL"))
	}
	next := clone(state)
	events := []string{}
	if e = step(&next, c, actor, func(t string) { events = append(events, t) }); e != nil {
		return reject(e)
	}
	next.Version = state.Version + 1
	ids := []string{}
	for i := range events {
		ids = append(ids, fmt.Sprintf("%d:%d", next.Version, i))
	}
	return Result{next, true, next.Version, ids, events, Project(next, actor), nil}
}
