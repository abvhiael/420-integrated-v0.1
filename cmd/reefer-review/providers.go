package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/420integrated/420-integrated/mail/reefermail"
	"github.com/420integrated/420-integrated/notifications/reefernotice"
	"github.com/420integrated/420-integrated/search/reeferprojection"

	mail420 "github.com/420integrated/420-integrated/mail"
	mailclient "github.com/420integrated/420-integrated/mail/client"
	reefer "github.com/420integrated/420-integrated/reefer-review"
	storage420 "github.com/420integrated/420-integrated/sdk/storage420"
	searchresult "github.com/420integrated/420-integrated/search/result"
)

// These private, explicitly configured provider bindings implement the existing
// ReeferReview consumer interfaces. Upstream gateway adoption and authority
// qualification belong to RR-R03 and RR-R05 through RR-R09.
type provider struct {
	spec       providerSpec
	token      string
	client     *http.Client
	chainID    uint64
	network    string
	ready      atomic.Bool
	origin     string
	mailSender string
}

type providerResponseError struct {
	status int
	code   string
}

func (e providerResponseError) Error() string { return fmt.Sprintf("provider HTTP %d", e.status) }

type providerHealth struct {
	ServiceID string                     `json:"service_id"`
	ChainID   uint64                     `json:"chain_id"`
	Network   string                     `json:"network"`
	Ready     bool                       `json:"ready"`
	Storage   reefer.BlobSecurityProfile `json:"storage_security"`
	Protocol  string                     `json:"protocol"`
	Origin    string                     `json:"origin"`
	Sender    string                     `json:"sender"`
}

func newProvider(spec providerSpec, c integratedConfig, client *http.Client) *provider {
	origin := ""
	if u, err := url.Parse(c.ArticleURL); err == nil {
		origin = u.Scheme + "://" + u.Host
	}
	return &provider{spec: spec, token: os.Getenv(spec.config.TokenEnv), client: client, chainID: c.ChainID, network: c.Network, origin: origin, mailSender: c.MailSender}
}

func providerHTTPClient() *http.Client {
	return &http.Client{
		Timeout: 5 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

func (p *provider) call(ctx context.Context, method, operation string, in, out any) error {
	if operation != "health" && !p.ready.Load() {
		if p.spec.name == "identity" {
			return reefer.ErrSessionUnavailable
		}
		return errors.New("provider not ready")
	}
	path := p.spec.config.Paths[operation]
	if path == "" {
		return errors.New("provider operation not configured")
	}
	var body io.Reader
	if in != nil {
		raw, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(p.spec.config.URL, "/")+path, body)
	if err != nil {
		return errors.New("invalid provider request")
	}
	req.Header.Set("Authorization", "Bearer "+p.token)
	req.Header.Set("Accept", "application/json")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("%s %s unavailable", p.spec.name, operation)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var failure struct {
			Error string `json:"error"`
		}
		_ = json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&failure)
		return providerResponseError{status: resp.StatusCode, code: failure.Error}
	}
	if out == nil {
		return nil
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, (8<<20)+1))
	if p.spec.name == "notifications" && operation == "publish" && err == nil && len(raw) <= 8<<20 {
		d := json.NewDecoder(bytes.NewReader(raw))
		d.DisallowUnknownFields()
		if d.Decode(out) != nil || d.Decode(new(any)) != io.EOF {
			return reefer.ErrNotificationReceipt
		}
		return nil
	}
	if err != nil || len(raw) > 8<<20 || json.Unmarshal(raw, out) != nil {
		return fmt.Errorf("%s %s invalid response", p.spec.name, operation)
	}
	return nil
}

func (p *provider) health(ctx context.Context) (h providerHealth, err error) {
	defer func() { p.ready.Store(err == nil) }()
	if err := p.call(ctx, http.MethodGet, "health", nil, &h); err != nil {
		return h, err
	}
	if !h.Ready || h.ServiceID != p.spec.service || h.ChainID != p.chainID || h.Network != p.network {
		return h, fmt.Errorf("%s identity or readiness mismatch", p.spec.name)
	}
	if p.spec.name == "identity" && (h.Protocol != reefer.WalletSessionProtocol || h.Origin != p.origin) {
		return h, errors.New("canonical Wallet gateway protocol required")
	}
	if p.spec.name == "rights" && h.Protocol != reefer.CanonicalRightsProtocol {
		return h, reefer.ErrRightsUnavailable
	}
	if p.spec.name == "search" && h.Protocol != reeferprojection.Protocol {
		return h, reefer.ErrIntegrationConfiguration
	}
	if p.spec.name == "mail" && (h.Protocol != reefermail.Protocol || h.Sender != p.mailSender) {
		return h, reefer.ErrIntegrationConfiguration
	}
	if p.spec.name == "notifications" && h.Protocol != reefernotice.Protocol {
		return h, reefer.ErrIntegrationConfiguration
	}
	if p.spec.name == "storage" {
		s := h.Storage
		if h.Protocol != reefer.CanonicalStorageProtocol || !s.Qualified420Storage || !s.EncryptedAtRest || !s.ExternalKeyCustody || !s.OwnerScopedAccess || !s.SHA256Integrity {
			return h, reefer.ErrStorageSecurity
		}
	}
	return h, nil
}

func (p *provider) Verify(ctx context.Context, token string) (reefer.SessionClaims, error) {
	var claims reefer.SessionClaims
	err := p.call(ctx, http.MethodPost, "verify", reefer.WalletSessionToken{Token: token, Audience: reefer.ServiceID}, &claims)
	return claims, sessionProviderError(err)
}

func (p *provider) Assert(context.Context, string, string) (string, error) {
	return "", reefer.ErrRightsProvenance
}

func (p *provider) AssertProvenance(ctx context.Context, req reefer.RightsAssertionRequest) (reefer.RightsProvenance, error) {
	var out reefer.RightsProvenance
	err := p.call(ctx, http.MethodPost, "assert", req, &out)
	return out, rightsProviderError(err)
}

type privateStorage struct {
	provider *provider
	profile  reefer.BlobSecurityProfile
}

func (s privateStorage) SecurityProfile() reefer.BlobSecurityProfile {
	if !s.provider.ready.Load() {
		return reefer.BlobSecurityProfile{}
	}
	return s.profile
}

func (s privateStorage) PutPrivate(ctx context.Context, owner, digest string, body []byte) (storage420.ObjectRef, error) {
	var out storage420.ObjectRef
	wallet, delegated, err := reefer.StorageWriteAuthority(ctx, owner)
	if err != nil {
		return out, err
	}
	err = s.provider.call(ctx, http.MethodPost, "put", struct {
		Owner       string `json:"owner"`
		OwnerWallet string `json:"owner_wallet"`
		Digest      string `json:"digest"`
		Delegated   bool   `json:"delegated"`
		Body        []byte `json:"body"`
	}{owner, wallet, digest, delegated, body}, &out)
	return out, err
}

func (s privateStorage) GetPrivate(ctx context.Context, owner string, ref storage420.ObjectRef) ([]byte, error) {
	var out struct {
		Body []byte `json:"body"`
	}
	err := s.provider.call(ctx, http.MethodPost, "get", struct {
		Owner  string               `json:"owner"`
		Object storage420.ObjectRef `json:"object"`
	}{owner, ref}, &out)
	return out.Body, err
}

func (p *provider) UpsertSearchResult(ctx context.Context, result searchresult.Result) error {
	return p.call(ctx, http.MethodPost, "upsert", result, nil)
}

func (p *provider) DeleteSearchResult(ctx context.Context, id string) error {
	return p.call(ctx, http.MethodPost, "delete", struct {
		ID string `json:"id"`
	}{id}, nil)
}

func (p *provider) ListSearchResults(ctx context.Context) ([]searchresult.Result, error) {
	var out []searchresult.Result
	err := p.call(ctx, http.MethodGet, "list", nil, &out)
	return out, err
}

func (p *provider) PublishReeferReview(ctx context.Context, req reefer.NotificationPublishRequest) (reefer.NotificationPublishReceipt, error) {
	var out reefer.NotificationPublishReceipt
	err := p.call(ctx, http.MethodPost, "publish", req, &out)
	if err == nil && !out.Valid(req) {
		err = reefer.ErrNotificationReceipt
	}
	return out, err
}

func (p *provider) Recipients(ctx context.Context, pub reefer.Publication) ([]string, error) {
	var out []string
	err := p.call(ctx, http.MethodPost, "recipients", struct {
		PublicationID string `json:"publication_id"`
		Revision      int    `json:"revision"`
	}{pub.ID, pub.Revision}, &out)
	return out, err
}

func (p *provider) Send(ctx context.Context, req mail420.SendRequest) (mail420.Message, error) {
	var out mail420.Message
	err := p.call(ctx, http.MethodPost, "send", req, &out)
	if err == nil && (out.ID == "" || out.Sender != req.Sender || out.Recipient != req.Recipient || out.Source != mail420.ServiceID) {
		err = errors.New("invalid Mail receipt")
	}
	return out, err
}

func rightsProviderError(err error) error {
	if err == nil {
		return nil
	}
	var response providerResponseError
	if errors.As(err, &response) && response.status == http.StatusForbidden {
		return reefer.ErrRightsInvalidated
	}
	return reefer.ErrRightsUnavailable
}

func (p *provider) VerifyRevision(ctx context.Context, e reefer.RightsProvenance) error {
	if p.spec.name != "rights" || e.ChainID != p.chainID || e.Network != p.network {
		return reefer.ErrRightsInvalidated
	}
	return rightsProviderError(p.call(ctx, http.MethodPost, "revalidate", e, nil))
}

func (p *provider) PublishReeferReviewMail(ctx context.Context, event reefermail.Event) (reefermail.Receipt, error) {
	if !p.ready.Load() {
		return reefermail.Receipt{}, reefer.ErrIntegrationConfiguration
	}
	return (mailclient.Client{BaseURL: strings.TrimRight(p.spec.config.URL, "/"), HTTP: p.client, AuthHeader: func(context.Context) (string, error) { return "Bearer " + p.token, nil }}).PublishReeferReview(ctx, event)
}
