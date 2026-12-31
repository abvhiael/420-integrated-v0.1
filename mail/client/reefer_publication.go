package client

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/420integrated/420-integrated/mail/reefermail"
	"github.com/420integrated/420-integrated/notifications/reefernotice"
	"io"
	"net/http"
	"strings"
	"time"
)

// The publication client is deliberately narrower than the general Mail
// client: fixed endpoint, authenticated TLS, bound receipt, no audience list.
func (c Client) PublishReeferReview(ctx context.Context, event reefermail.Event) (reefermail.Receipt, error) {
	var out reefermail.Receipt
	if !reefernotice.HTTPS(c.BaseURL, true) || c.AuthHeader == nil {
		return out, reefernotice.ErrUnavailable
	}
	auth, e := c.AuthHeader(ctx)
	if e != nil || !strings.HasPrefix(auth, "Bearer ") || !reefernotice.ValidSecret(strings.TrimPrefix(auth, "Bearer ")) {
		return out, reefernotice.ErrUnavailable
	}
	raw, e := json.Marshal(event)
	if e != nil {
		return out, e
	}
	req, e := http.NewRequestWithContext(ctx, "POST", c.BaseURL+reefermail.ProviderPath+"publish", bytes.NewReader(raw))
	if e != nil {
		return out, e
	}
	req.Header.Set("Authorization", auth)
	req.Header.Set("Content-Type", "application/json")
	hc := http.Client{}
	if c.HTTP != nil {
		hc = *c.HTTP
	}
	hc.Timeout = 10 * time.Second
	hc.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, e := hc.Do(req)
	if e != nil {
		return out, reefernotice.ErrUnavailable
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 || resp.TLS == nil || !strings.HasPrefix(resp.Header.Get("Content-Type"), "application/json") {
		return out, reefernotice.ErrUnavailable
	}
	b, e := io.ReadAll(io.LimitReader(resp.Body, 8193))
	if e != nil || len(b) > 8192 {
		return out, reefernotice.ErrUnavailable
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if d.Decode(&out) != nil || d.Decode(new(any)) != io.EOF || !out.Valid(event) {
		return reefermail.Receipt{}, reefernotice.ErrUnavailable
	}
	return out, nil
}
