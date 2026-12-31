package reefernotice

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const Protocol = "reefer-notifications-canonical-v1"
const SourceService = "420/service/reefer-review/v1"
const TargetService = "420/service/notifications/v1"
const ProviderPath = "/v1/internal/reefer-review/notifications/"
const SourcePath = "/v1/internal/notification-authority/"
const UserPath = "/v1/reefer-review/notifications/"

var ErrUnavailable = errors.New("ReeferReview notification unavailable")
var pubID = regexp.MustCompile("^pub_[a-f0-9]{24}$")
var word = regexp.MustCompile("^0x[a-f0-9]{64}$")
var digest = regexp.MustCompile("^[a-f0-9]{64}$")

func Hash(v any) string {
	raw, _ := json.Marshal(v)
	h := sha256.Sum256(raw)
	return hex.EncodeToString(h[:])
}
func ValidSecret(s string) bool {
	return len(s) >= 32 && len(s) <= 256 && !strings.ContainsAny(s, " \t\r\n,")
}
func HTTPS(raw string, origin bool) bool {
	u, e := url.Parse(raw)
	return e == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && u.RawQuery == "" && !u.ForceQuery && u.Fragment == "" && u.RawPath == "" && u.Opaque == "" && !strings.HasSuffix(raw, "/") && (!origin || u.Path == "")
}

type Event struct {
	TargetService  string
	EventID        string
	SourceService  string
	PublicationID  string
	Revision       int
	Title          string
	CanonicalURL   string
	RightsClaim    string
	ChainID        uint64
	BlockNumber    uint64
	BlockHash      string
	IdempotencyKey string
	Network        string
	GenesisHash    string
	PublishedAt    time.Time
}

func EventID(id string, revision int) string {
	return fmt.Sprintf("reefer-review:%s:revision:%d", id, revision)
}
func Key(id string, revision int) string {
	h := sha256.Sum256([]byte(strings.Join([]string{"420/REEFER-REVIEW/INTEGRATION/V1", "notifications", id, fmt.Sprint(revision), ""}, "\x00")))
	return "reefer-notifications-" + hex.EncodeToString(h[:])
}
func validWord(s string) bool { return word.MatchString(s) && s != "0x"+strings.Repeat("0", 64) }
func (e Event) Valid(base, network string, chain uint64) bool {
	return pubID.MatchString(e.PublicationID) && e.Revision > 0 && e.EventID == EventID(e.PublicationID, e.Revision) && e.IdempotencyKey == Key(e.PublicationID, e.Revision) && e.TargetService == TargetService && e.SourceService == SourceService && e.Title == "" && HTTPS(base, false) && e.CanonicalURL == base+"/articles/"+e.PublicationID && e.ChainID == chain && chain > 0 && network != "" && e.Network == network && e.BlockNumber > 0 && validWord(e.BlockHash) && validWord(e.GenesisHash) && validWord(e.RightsClaim) && !e.PublishedAt.IsZero() && !e.PublishedAt.After(time.Now().Add(time.Minute))
}
func (e Event) Digest() string { e.PublishedAt = e.PublishedAt.UTC(); return Hash(e) }

type Receipt struct {
	DeliveryID     string
	AcceptedAt     time.Time
	Accepted       bool
	Suppressed     bool
	EventID        string
	IdempotencyKey string
	EventDigest    string
}

func NewReceipt(e Event, accepted bool, now time.Time) Receipt {
	r := Receipt{Accepted: accepted, Suppressed: !accepted, EventID: e.EventID, IdempotencyKey: e.IdempotencyKey, EventDigest: e.Digest()}
	if accepted {
		r.DeliveryID = "rr-notice-" + e.Digest()
		r.AcceptedAt = now.UTC()
	}
	return r
}
func (r Receipt) Valid(e Event) bool {
	if r.EventID != e.EventID || r.IdempotencyKey != e.IdempotencyKey || r.EventDigest != e.Digest() || r.Accepted == r.Suppressed {
		return false
	}
	if r.Accepted {
		return r.DeliveryID == "rr-notice-"+e.Digest() && !r.AcceptedAt.IsZero() && !r.AcceptedAt.Before(e.PublishedAt) && !r.AcceptedAt.After(time.Now().Add(time.Minute))
	}
	return r.DeliveryID == "" && r.AcceptedAt.IsZero()
}

type Approval struct {
	EventDigest string
	Eligible    bool
}
type SessionRequest struct{ Token string }
type Principal struct {
	ID             string
	SessionBinding string
}

func (p Principal) Valid() bool {
	return digest.MatchString(p.ID) && digest.MatchString(p.SessionBinding)
}
