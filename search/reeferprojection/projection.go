// Package reeferprojection implements the scoped public application projection.
// ReeferReview is the publication authority; 420Indexer verifies chain evidence.
package reeferprojection

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/420integrated/420-integrated/search/architecture"
	"github.com/420integrated/420-integrated/search/indexerclient"
	"github.com/420integrated/420-integrated/search/query"
	"github.com/420integrated/420-integrated/search/ranking"
	"github.com/420integrated/420-integrated/search/result"
)

const Protocol = "reefer-search-canonical-v1"
const Service = "420/service/search/v1"
const Owner = "420/service/reefer-review/v1"
const SourcePath = "/v1/internal/search-projections"
const ProviderPath = "/v1/internal/reefer-review/"
const DiscoveryPath = "/v1/discovery/reefer-review"
const Category = "reefer_review_article"
const Prefix = "reefer-review:"
const Authority = "ReeferReview PUBLIC publication derived from qualified 420Rights provenance; ReeferReview remains publication authority"
const MaxItems = 512
const MaxBytes = 8 << 20

var ErrUnavailable = errors.New("ReeferReview public projection unavailable")
var idPattern = regexp.MustCompile("^pub_[0-9a-f]{24}$")
var hashPattern = regexp.MustCompile("^0x[0-9a-f]{64}$")
var resultID = regexp.MustCompile("^srch_[0-9a-f]{64}$")

type Item struct {
	Revision int           `json:"revision"`
	Result   result.Result `json:"result"`
}
type Snapshot struct {
	Service     string `json:"service_id"`
	Protocol    string `json:"protocol"`
	Chain       uint64 `json:"chain_id"`
	Network     string `json:"network"`
	GenesisHash string `json:"genesis_hash,omitempty"`
	Items       []Item `json:"items"`
}
type Reader interface {
	Qualified(context.Context) error
	Status(context.Context) (indexerclient.Status, error)
	Block(context.Context, string) (indexerclient.Block, error)
}
type Consumer struct {
	origin, sourceToken, providerToken, network, articleBase string
	chain                                                    uint64
	http                                                     *http.Client
	reader                                                   Reader
}

func ValidToken(s string) bool {
	return len(s) >= 32 && len(s) <= 256 && !strings.ContainsAny(s, " \t\r\n,")
}
func Authorized(r *http.Request, token string) bool {
	return ValidToken(token) && len(r.Header.Values("Authorization")) == 1 && subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+token)) == 1
}
func validURL(raw string, origin bool) bool {
	u, e := url.Parse(raw)
	return e == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && u.RawQuery == "" && !u.ForceQuery && u.Fragment == "" && u.RawPath == "" && u.Opaque == "" && (!origin || u.Path == "") && strings.TrimRight(raw, "/") == raw
}
func ValidArticleBase(s string) bool { return validURL(s, false) }
func New(origin, sourceToken, providerToken, articleBase, network string, chain uint64, reader Reader, client *http.Client) (*Consumer, error) {
	if !validURL(origin, true) || !validURL(articleBase, false) || !ValidToken(sourceToken) || !ValidToken(providerToken) || sourceToken == providerToken || network == "" || chain == 0 || reader == nil {
		return nil, ErrUnavailable
	}
	c := http.Client{Transport: &http.Transport{Proxy: nil, TLSHandshakeTimeout: 3 * time.Second, ResponseHeaderTimeout: 10 * time.Second, MaxConnsPerHost: 4}}
	if client != nil {
		c = *client
	}
	c.Timeout = 15 * time.Second
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &Consumer{origin, sourceToken, providerToken, network, articleBase, chain, &c, reader}, nil
}
func (c *Consumer) valid(r result.Result) bool {
	id := strings.TrimPrefix(r.SourceKey, Prefix)
	p := r.Provenance
	return r.Validate() == nil && idPattern.MatchString(id) && r.SourceKey == Prefix+id && r.Domain == architecture.DomainAsset && r.Mode == architecture.SearchModeDiscovery && r.Presentation.Category == Category && r.Presentation.CanonicalURL == c.articleBase+"/articles/"+id && p.Source == architecture.SourceRights && p.Authority == Authority && p.ChainID == c.chain && p.BlockNumber != nil && *p.BlockNumber > 0 && hashPattern.MatchString(p.BlockHash) && p.Finality == result.FinalityFinalized && p.TransactionHash == "" && p.LogIndex == nil && p.IndexedHeight == nil && p.SafeHeight == nil && p.FinalizedHeight == nil && !r.Sponsorship.Sponsored && r.Sponsorship.Label == "" && r.Sponsorship.Campaign == "" && r.Ranking.Ranker == "unranked" && r.Ranking.Score == 0 && len(r.Ranking.Signals) == 0 && len(r.Presentation.Tags) == 2 && r.Presentation.Tags[0] == "reefer-review" && r.Presentation.Tags[1] == "article" && len(r.Presentation.Title) <= 1024 && len(r.Presentation.Snippet) <= 4096 && len(r.Presentation.Subtitle) <= 256
}
func (c *Consumer) snapshot(ctx context.Context) (Snapshot, error) {
	var s Snapshot
	if c == nil {
		return s, ErrUnavailable
	}
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, c.origin+SourcePath, nil)
	if e != nil {
		return s, ErrUnavailable
	}
	req.Header.Set("Authorization", "Bearer "+c.sourceToken)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Cache-Control", "no-store")
	resp, e := c.http.Do(req)
	if e != nil {
		return s, ErrUnavailable
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 || resp.TLS == nil || !strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json") {
		return s, ErrUnavailable
	}
	raw, e := io.ReadAll(io.LimitReader(resp.Body, MaxBytes+1))
	if e != nil || len(raw) > MaxBytes {
		return s, ErrUnavailable
	}
	d := json.NewDecoder(strings.NewReader(string(raw)))
	d.DisallowUnknownFields()
	if d.Decode(&s) != nil || d.Decode(new(any)) != io.EOF || s.Service != Owner || s.Protocol != Protocol || s.Chain != c.chain || s.Network != c.network || s.Items == nil || len(s.Items) > MaxItems {
		return Snapshot{}, ErrUnavailable
	}
	if len(s.Items) > 0 && (!hashPattern.MatchString(s.GenesisHash) || s.GenesisHash == "0x"+strings.Repeat("0", 64)) {
		return Snapshot{}, ErrUnavailable
	}
	seen := map[string]bool{}
	for _, i := range s.Items {
		if i.Revision < 1 || !c.valid(i.Result) || seen[i.Result.ID] {
			return Snapshot{}, ErrUnavailable
		}
		seen[i.Result.ID] = true
	}
	return s, nil
}
func (c *Consumer) Discover(ctx context.Context, q string) ([]result.Result, error) {
	if c == nil || len(q) < 1 || len(q) > 256 || strings.TrimSpace(q) != q || strings.ContainsAny(q, "\r\n\t\x00") {
		return nil, ErrUnavailable
	}
	plan, e := query.Parse(q)
	if e != nil {
		return nil, e
	}
	if e = c.reader.Qualified(ctx); e != nil {
		return nil, ErrUnavailable
	}
	st, e := c.reader.Status(ctx)
	if e != nil || st.ChainID != strconv.FormatUint(c.chain, 10) || st.Authoritative || !hashPattern.MatchString(st.IndexedHeadHash) {
		return nil, ErrUnavailable
	}
	safe, e := strconv.ParseUint(st.Finality.SafeHead, 10, 64)
	if e != nil || safe == 0 || (st.Finality.Mode != "finalized" && st.Finality.Mode != "confirmations") {
		return nil, ErrUnavailable
	}
	if st.Finality.Mode == "confirmations" {
		n, e := strconv.ParseUint(st.Finality.Confirmations, 10, 64)
		if e != nil || n == 0 {
			return nil, ErrUnavailable
		}
	}
	head, e := strconv.ParseUint(st.IndexedHead, 10, 64)
	if e != nil || safe > head {
		return nil, ErrUnavailable
	}
	ctx = indexerclient.WithCheckpoint(ctx, st)
	snap, e := c.snapshot(ctx)
	if e != nil {
		return nil, e
	}
	if len(snap.Items) > 0 {
		genesis, e := c.reader.Block(ctx, "0")
		if e != nil || genesis.ChainID != st.ChainID || genesis.Number != "0" || !strings.EqualFold(genesis.Hash, snap.GenesisHash) {
			return nil, ErrUnavailable
		}
	}
	out := make([]result.Result, 0)
	blocks := map[uint64]indexerclient.Block{}
	term := strings.ToLower(plan.Normalized)
	for _, i := range snap.Items {
		r := i.Result
		if !strings.Contains(strings.ToLower(r.Presentation.Title+" "+r.Presentation.Snippet+" "+r.Presentation.Subtitle), term) && strings.ToLower(r.SourceKey) != term {
			continue
		}
		n := *r.Provenance.BlockNumber
		if n > safe {
			continue
		}
		b, ok := blocks[n]
		if !ok {
			b, e = c.reader.Block(ctx, strconv.FormatUint(n, 10))
			if e != nil {
				return nil, ErrUnavailable
			}
			blocks[n] = b
		}
		if b.ChainID != st.ChainID || b.Number != strconv.FormatUint(n, 10) || !strings.EqualFold(b.Hash, r.Provenance.BlockHash) {
			continue
		}
		if n == head && !strings.EqualFold(b.Hash, st.IndexedHeadHash) {
			return nil, ErrUnavailable
		}
		r.Provenance.IndexedHeight = &head
		r.Provenance.SafeHeight = &safe
		if st.Finality.Mode == "finalized" {
			r.Provenance.FinalizedHeight = &safe
		} else {
			r.Provenance.Finality = result.FinalitySafe
		}
		out = append(out, r)
	}
	after, e := c.reader.Status(ctx)
	if e != nil || after.CheckCheckpoint(ctx) != nil {
		return nil, ErrUnavailable
	}
	// Re-read authority after Indexer work. A changed revision or lifecycle must
	// never return the earlier snapshot, even when Indexer itself has not moved.
	current, e := c.snapshot(ctx)
	if e != nil {
		return nil, e
	}
	b1, _ := json.Marshal(snap)
	b2, _ := json.Marshal(current)
	if string(b1) != string(b2) {
		return nil, ErrUnavailable
	}
	after, e = c.reader.Status(ctx)
	if e != nil || after.CheckCheckpoint(ctx) != nil {
		return nil, ErrUnavailable
	}
	ranked, e := ranking.Rank(plan, out)
	if e != nil {
		return nil, e
	}
	if len(ranked) > 20 {
		ranked = ranked[:20]
	}
	return ranked, nil
}
func jsonOut(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536))
	d.DisallowUnknownFields()
	return d.Decode(v) == nil && d.Decode(new(any)) == io.EOF
}
func (c *Consumer) Handler() http.Handler {
	slots := make(chan struct{}, 4)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if c == nil {
			http.Error(w, "projection unavailable", 503)
			return
		}
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			http.Error(w, "projection busy", 503)
			return
		}
		if r.URL.Path == DiscoveryPath {
			q, e := url.ParseQuery(r.URL.RawQuery)
			if r.Method != http.MethodGet || e != nil || len(q) != 1 || len(q["q"]) != 1 || q.Get("q") == "" || len(q.Get("q")) > 256 {
				http.Error(w, "invalid query", 400)
				return
			}
			items, e := c.Discover(r.Context(), q.Get("q"))
			if e != nil {
				http.Error(w, "projection unavailable", 503)
				return
			}
			jsonOut(w, struct {
				Source             string          `json:"source"`
				CanonicalAuthority bool            `json:"canonicalAuthority"`
				Items              []result.Result `json:"items"`
			}{Owner, false, items})
			return
		}
		if !Authorized(r, c.providerToken) {
			http.Error(w, "unauthorized", 401)
			return
		}
		if r.URL.RawQuery != "" {
			http.Error(w, "invalid query", 400)
			return
		}
		op := strings.TrimPrefix(r.URL.Path, ProviderPath)
		if op == "health" && r.Method == http.MethodGet {
			// Verify the Indexer boundary. The source is checked on each projection
			// operation, avoiding a circular startup dependency.
			if e := c.reader.Qualified(r.Context()); e != nil {
				http.Error(w, "indexer unavailable", 503)
				return
			}
			jsonOut(w, map[string]any{"service_id": Service, "chain_id": c.chain, "network": c.network, "ready": true, "protocol": Protocol})
			return
		}
		if (op == "list" && r.Method != http.MethodGet) || ((op == "upsert" || op == "delete") && r.Method != http.MethodPost) || (op != "list" && op != "upsert" && op != "delete") {
			http.Error(w, "invalid operation", 405)
			return
		}
		var proposed result.Result
		var deletion struct {
			ID string `json:"id"`
		}
		if op == "upsert" && (!decode(w, r, &proposed) || !c.valid(proposed)) {
			http.Error(w, "invalid projection", 400)
			return
		}
		if op == "delete" && (!decode(w, r, &deletion) || !resultID.MatchString(deletion.ID)) {
			http.Error(w, "invalid projection id", 400)
			return
		}
		s, e := c.snapshot(r.Context())
		if e != nil {
			http.Error(w, "projection unavailable", 503)
			return
		}
		rows := make([]result.Result, 0, len(s.Items))
		for _, i := range s.Items {
			rows = append(rows, i.Result)
			if op == "upsert" && i.Result.ID == proposed.ID {
				a, _ := json.Marshal(i.Result)
				b, _ := json.Marshal(proposed)
				if string(a) == string(b) {
					w.WriteHeader(204)
					return
				}
			}
			if op == "delete" && i.Result.ID == deletion.ID {
				http.Error(w, "publication still public", 409)
				return
			}
		}
		switch op {
		case "list":
			jsonOut(w, rows)
		case "delete":
			w.WriteHeader(204)
		default:
			http.Error(w, "obsolete projection", 409)
		}
	})
}
