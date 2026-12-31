package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	reefer "github.com/420integrated/420-integrated/reefer-review"
)

func sessionProviderError(err error) error {
	if err == nil {
		return nil
	}
	var response providerResponseError
	if errors.As(err, &response) {
		switch response.code {
		case "SESSION_EXPIRED":
			return reefer.ErrSessionExpired
		case "SESSION_REVOKED":
			return reefer.ErrSessionRevoked
		case "SESSION_SCOPE":
			return reefer.ErrSessionScope
		case "INVALID_SESSION":
			return reefer.ErrSessionInvalid
		case "SESSION_REQUIRED":
			return reefer.ErrSessionRequired
		}
	}
	return reefer.ErrSessionUnavailable
}

func walletReply(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(body)
}

func walletFailure(w http.ResponseWriter, err error) {
	code, name := 401, "SESSION_REQUIRED"
	switch {
	case errors.Is(err, reefer.ErrSessionUnavailable):
		code, name = 503, "SESSION_VERIFIER_UNAVAILABLE"
	case errors.Is(err, reefer.ErrSessionScope):
		code, name = 403, "SESSION_SCOPE"
	case errors.Is(err, reefer.ErrSessionExpired):
		name = "SESSION_EXPIRED"
	case errors.Is(err, reefer.ErrSessionRevoked):
		name = "SESSION_REVOKED"
	case errors.Is(err, reefer.ErrSessionInvalid):
		name = "INVALID_SESSION"
	}
	walletReply(w, code, map[string]string{"error": name})
}

func walletDecode(w http.ResponseWriter, r *http.Request, dst any) bool {
	if r.Header.Get("Content-Type") != "application/json" || r.Header.Get("Content-Encoding") != "" {
		return false
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
	d.DisallowUnknownFields()
	return d.Decode(dst) == nil && d.Decode(new(any)) == io.EOF
}

// Browser and Go clients never receive the service credential. The only
// allowed upstream operations are fixed and the gateway independently
// validates the Wallet proof and session authority.
func walletSessionProxy(p *provider, origin string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origins := r.Header.Values("Origin")
		sites := r.Header.Values("Sec-Fetch-Site")
		if r.URL.RawQuery != "" || r.URL.RawPath != "" || len(origins) > 1 || (len(origins) == 1 && origins[0] != origin) || len(sites) > 1 || (len(sites) == 1 && sites[0] != "same-origin" && sites[0] != "none") || len(r.Header.Values("Authorization")) > 1 {
			walletReply(w, 403, map[string]string{"error": "FORBIDDEN"})
			return
		}
		path := strings.TrimPrefix(r.URL.Path, "/v1/wallet/session/")
		switch path {
		case "config":
			if r.Method != http.MethodGet {
				break
			}
			if !p.ready.Load() {
				walletFailure(w, reefer.ErrSessionUnavailable)
				return
			}
			walletReply(w, 200, reefer.WalletSessionConfig{Origin: origin, ChainID: p.chainID, Network: p.network, Protocol: reefer.WalletSessionProtocol})
			return
		case "begin", "complete":
			if r.Method != http.MethodPost {
				break
			}
			var in, out any
			if path == "begin" {
				in, out = new(reefer.WalletSessionBegin), new(reefer.WalletSessionChallenge)
			} else {
				in, out = new(reefer.WalletSessionComplete), new(reefer.WalletSessionGrant)
			}
			if r.Header.Get("Authorization") != "" || !walletDecode(w, r, in) {
				walletReply(w, 400, map[string]string{"error": "BAD_JSON"})
				return
			}
			if err := p.call(r.Context(), http.MethodPost, path, in, out); err != nil {
				walletFailure(w, sessionProviderError(err))
				return
			}
			walletReply(w, 200, out)
			return
		case "status", "logout":
			if (path == "status" && r.Method != http.MethodGet) || (path == "logout" && r.Method != http.MethodPost) {
				break
			}
			header := r.Header.Get("Authorization")
			token := strings.TrimPrefix(header, "Bearer ")
			if token == header || token == "" || strings.ContainsAny(token, " \t\r\n,") {
				walletFailure(w, reefer.ErrSessionRequired)
				return
			}
			if path == "status" {
				claims, err := (reefer.SessionSecurity{Verifier: p, ExpectedChainID: p.chainID, ExpectedNetwork: p.network}).Verify(r.Context(), token)
				if err != nil {
					walletFailure(w, err)
					return
				}
				walletReply(w, 200, claims)
				return
			}
			var out struct {
				Revoked bool `json:"revoked"`
			}
			err := p.call(r.Context(), http.MethodPost, "logout", reefer.WalletSessionToken{Token: token, Audience: reefer.ServiceID}, &out)
			if err != nil || !out.Revoked {
				walletFailure(w, reefer.ErrSessionUnavailable)
				return
			}
			walletReply(w, 200, out)
			return
		default:
			walletReply(w, 404, map[string]string{"error": "NOT_FOUND"})
			return
		}
		walletReply(w, 405, map[string]string{"error": "METHOD_NOT_ALLOWED"})
	})
}
