package sdk

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strconv"

	"github.com/420integrated/420-integrated/location/uikit"
)

// PlacesPage is an additive, read-only v1 interface. The original map route
// remains unchanged for existing consumers. No cookies, authorization or
// redirect following are used by this public client.
func (c Client) PlacesPage(ctx context.Context, q uikit.PlaceQuery) (uikit.PlacePage, error) {
	var result envelope[uikit.PlacePage]
	if q.Validate() != nil {
		return result.Data, uikit.ErrPageInvalid
	}
	base, err := url.Parse(c.BaseURL)
	if err != nil || base == nil || (base.Scheme != "http" && base.Scheme != "https") || base.Host == "" ||
		base.User != nil || base.RawQuery != "" || base.Fragment != "" || (base.Path != "" && base.Path != "/") {
		return result.Data, errors.New("invalid public source origin")
	}
	base.Path = "/v1/places/page"
	values := url.Values{"category": {q.Category}, "query": {q.Query}, "limit": {strconv.Itoa(q.Limit)}, "offset": {strconv.Itoa(q.Offset)}}
	if q.Revision != "" {
		values.Set("revision", q.Revision)
	}
	base.RawQuery = values.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base.String(), nil)
	if err != nil {
		return result.Data, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Cache-Control", "no-store")
	client := http.Client{}
	if c.HTTP != nil {
		client = *c.HTTP
	}
	client.Jar = nil
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	res, err := client.Do(req)
	if err != nil {
		return result.Data, err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusConflict {
		return result.Data, uikit.ErrPageChanged
	}
	media, _, err := mime.ParseMediaType(res.Header.Get("Content-Type"))
	if res.StatusCode != http.StatusOK || err != nil || media != "application/json" || res.ContentLength > maxResponseBytes {
		return result.Data, errors.New("public source unavailable")
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxResponseBytes+1))
	if err != nil || len(raw) > maxResponseBytes {
		return result.Data, errors.New("public response too large or unavailable")
	}
	// Reject duplicate object keys before typed decoding (encoding/json normally
	// silently accepts duplicates). Bound depth for malformed nested input.
	d := json.NewDecoder(bytes.NewReader(raw))
	if err = uniqueJSON(d, 0); err != nil {
		return result.Data, err
	}
	if _, err = d.Token(); err != io.EOF {
		return result.Data, errors.New("trailing public data")
	}
	d = json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err = d.Decode(&result); err != nil || result.Version != Version || uikit.ValidatePlacePage(result.Data, q) != nil {
		return uikit.PlacePage{}, uikit.ErrPageInvalid
	}
	return result.Data, nil
}

func uniqueJSON(d *json.Decoder, depth int) error {
	if depth > 16 {
		return errors.New("public JSON nesting limit")
	}
	t, err := d.Token()
	if err != nil {
		return err
	}
	switch t {
	case json.Delim('{'):
		seen := map[string]bool{}
		for d.More() {
			k, err := d.Token()
			key, ok := k.(string)
			if err != nil || !ok || seen[key] {
				return errors.New("invalid or duplicate public key")
			}
			seen[key] = true
			if err = uniqueJSON(d, depth+1); err != nil {
				return err
			}
		}
	case json.Delim('['):
		for d.More() {
			if err := uniqueJSON(d, depth+1); err != nil {
				return err
			}
		}
	default:
		return nil
	}
	_, err = d.Token()
	return err
}
