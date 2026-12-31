package reefermail

import (
	"github.com/420integrated/420-integrated/notifications/reefernotice"
	"regexp"
	"time"
)

const Protocol = "reefer-mail-canonical-v1"
const ServiceID = "420/service/mail/v1"
const ProviderPath = "/v1/internal/reefer-review/mail/"
const AuthorityPath = "/v1/internal/mail-publication-authority"
const PreferencePath = "/v1/reefer-review/mail/preference"

var identity = regexp.MustCompile("^[A-Za-z0-9._:-]{1,128}$")

func ValidIdentity(s string) bool { return identity.MatchString(s) }

type Event struct {
	Source      string
	Target      string
	Sender      string
	Key         string
	Publication reefernotice.Event
}

func NewEvent(p reefernotice.Event, sender string) Event {
	return Event{Source: reefernotice.SourceService, Target: ServiceID, Sender: sender, Key: "reefer-mail-" + reefernotice.Hash([]any{"420/REEFER/MAIL/V1", p.ChainID, p.Network, p.GenesisHash, p.PublicationID, p.Revision, sender}), Publication: p}
}
func (e Event) Valid(base, network, sender string, chain uint64) bool {
	return ValidIdentity(sender) && e == NewEvent(e.Publication, sender) && e.Publication.Valid(base, network, chain)
}
func (e Event) Digest() string {
	e.Publication.PublishedAt = e.Publication.PublishedAt.UTC()
	return reefernotice.Hash(e)
}
func (e Event) RecipientKey(owner string) string {
	return "reefer-mail-delivery-" + reefernotice.Hash([]any{e.Key, owner})
}

type Receipt struct {
	Key, EventDigest, ReceiptID, Status string
	CompletedAt                         time.Time
}

func NewReceipt(e Event, delivered bool, now time.Time) Receipt {
	status := "suppressed"
	if delivered {
		status = "delivered"
	}
	return Receipt{e.Key, e.Digest(), "rr-mail-" + e.Digest(), status, now.UTC()}
}
func (r Receipt) Valid(e Event) bool {
	return r.Key == e.Key && r.EventDigest == e.Digest() && r.ReceiptID == "rr-mail-"+e.Digest() && (r.Status == "delivered" || r.Status == "suppressed") && !r.CompletedAt.IsZero() && !r.CompletedAt.Before(e.Publication.PublishedAt) && !r.CompletedAt.After(time.Now().Add(time.Minute))
}

type Preference struct {
	Revision       uint64
	Enabled, Muted bool
	ConsentAt      time.Time
}
type PreferenceUpdate struct {
	Enabled, Muted   bool
	ExpectedRevision uint64
}
