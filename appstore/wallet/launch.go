package wallet

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/420integrated/420-integrated/appstore/hardening"
	"github.com/420integrated/420-integrated/indexer/model"
)

const ReceiverMarker = `<meta name="420wallet-appstore-receiver" content="v1">`

var serviceHash = regexp.MustCompile(`^0x[0-9a-f]{64}$`)

type Release struct {
	ServiceID string `json:"serviceId"`
	Version   uint32 `json:"version"`
	Origin    string `json:"origin"`
	URL       string `json:"url"`
}

type LaunchPolicy struct {
	receiver *url.URL
	chainID  uint64
	releases map[string]Release
}

func LoadLaunchPolicy(path, receiver string, chainID uint64) (*LaunchPolicy, error) {
	if path == "" || receiver == "" {
		return nil, nil
	}
	target, err := launchURL(receiver)
	if err != nil || !strings.HasSuffix(target.Path, "/appstore-launch.html") {
		return nil, errors.New("invalid Wallet launch receiver URL")
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var document struct {
		Schema   string    `json:"schema"`
		ChainID  uint64    `json:"chainId"`
		Releases []Release `json:"releases"`
	}
	dec := json.NewDecoder(file)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&document); err != nil {
		return nil, err
	}
	if err := dec.Decode(new(any)); err != io.EOF || document.Schema != "420-appstore-launch-v1" || chainID != document.ChainID {
		return nil, errors.New("invalid AppStore launch policy")
	}
	policy := &LaunchPolicy{receiver: target, chainID: chainID, releases: make(map[string]Release)}
	for _, release := range document.Releases {
		destination, err := launchURL(release.URL)
		if err != nil || !serviceHash.MatchString(release.ServiceID) || release.Version == 0 ||
			release.Origin != "https://"+destination.Host {
			return nil, errors.New("invalid AppStore launch release")
		}
		if _, exists := policy.releases[release.ServiceID]; exists {
			return nil, errors.New("duplicate AppStore launch release")
		}
		policy.releases[release.ServiceID] = release
	}
	return policy, nil
}

func launchURL(raw string) (*url.URL, error) {
	if err := hardening.ValidatePublicURL(raw); err != nil {
		return nil, err
	}
	u, err := url.Parse(raw)
	if err != nil || u.RawQuery != "" || u.ForceQuery || strings.ContainsAny(raw, "#\\") ||
		u.Host != strings.ToLower(u.Host) || u.Port() == "443" || !strings.Contains(u.Hostname(), ".") || u.String() != raw {
		return nil, ErrInvalidHandoff
	}
	return u, nil
}

// Available verifies the configured HTTPS receiver serves the supported Wallet page.
// Redirects and generic SPA fallback pages leave launch disabled.
func (p *LaunchPolicy) Available(ctx context.Context) bool {
	if p == nil || len(p.releases) == 0 {
		return false
	}
	client := &http.Client{Timeout: 4 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.receiver.String(), nil)
	if err != nil {
		return false
	}
	res, err := client.Do(req)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 16*1024))
	return err == nil && res.StatusCode == http.StatusOK && strings.Contains(string(raw), ReceiverMarker)
}

// URI carries navigation context only. The Wallet receiver checks its own
// release pin and chain state before offering an explicit continuation.
func (p *LaunchPolicy) URI(checkpoint model.RegistryCheckpoint, id string, version uint32) string {
	if p == nil || !checkpoint.Valid() || checkpoint.ChainID != p.chainID {
		return ""
	}
	release, ok := p.releases[id]
	if !ok || release.Version != version {
		return ""
	}
	query := url.Values{
		"chainId":     {strconv.FormatUint(p.chainID, 10)},
		"serviceId":   {id},
		"version":     {strconv.FormatUint(uint64(version), 10)},
		"destination": {release.URL},
		"checkpoint":  {fmt.Sprintf("%d", checkpoint.FinalizedBlock)},
		"blockHash":   {checkpoint.FinalizedHash},
	}.Encode()
	return p.receiver.String() + "#" + query
}
