package reeferreview

import (
	"context"
	"github.com/420integrated/420-integrated/mail/reefermail"
	"github.com/420integrated/420-integrated/notifications/reefernotice"
	"net/http"
)

type MailPublicationClient interface {
	PublishReeferReviewMail(context.Context, reefermail.Event) (reefermail.Receipt, error)
}
type CanonicalMailAdapter struct {
	Client                 MailPublicationClient
	Sender, ArticleBaseURL string
}

func (a CanonicalMailAdapter) Published(ctx context.Context, p Publication) error {
	if a.Client == nil || !reefermail.ValidIdentity(a.Sender) {
		return ErrIntegrationConfiguration
	}
	proof, e := notificationEvent(p, a.ArticleBaseURL)
	if e != nil {
		return e
	}
	event := reefermail.NewEvent(proof, a.Sender)
	receipt, e := a.Client.PublishReeferReviewMail(ctx, event)
	if e != nil {
		return e
	}
	if !receipt.Valid(event) {
		return ErrIntegrationConfiguration
	}
	return nil
}

// Reuse the already qualified publication provenance authority with a
// distinct Mail-only credential and fixed publication-only path; no session
// introspection or Notifications authority credential is shared.
func MailPublicationAuthority(s Service, security SessionSecurity, base, credential string) http.Handler {
	h := NotificationAuthorityHandler(s, security, base, credential)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != reefermail.AuthorityPath {
			http.NotFound(w, r)
			return
		}
		q := r.Clone(r.Context())
		q.URL.Path = reefernotice.SourcePath + "publication"
		h.ServeHTTP(w, q)
	})
}
