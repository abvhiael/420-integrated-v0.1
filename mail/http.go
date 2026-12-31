package mail

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/420integrated/420-integrated/mail/reefermail"
	appgateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
)

type AuthenticateFunc func(*http.Request) (string, error)

type HTTPHandler struct {
	Service          *Service
	Authenticate     AuthenticateFunc
	Account420       *appgateway.Gateway // explicit optional wallet-free inbox SSO, no other rights
	Onboarding       *OnboardingService
	Security         *SecurityService
	WalletActions    *WalletActionService
	Connectors       *ConnectorService
	DiscordSync      *DiscordSyncService
	TelegramSync     *TelegramSyncService
	DiscordDelivery  *DiscordDeliveryService
	TelegramDelivery *TelegramDeliveryService
	DiscordWallet    *DiscordWalletVerificationService
	SignalShare      *SignalShareService
	ShutterBudNotice http.Handler
	ReeferMail       *ReeferMailHandler
}

// Enable420ID binds 420Mail's wallet-independent personal mailbox access
// to an exact approved confidential 420ID application. This is not a mail
// forwarding, organization, wallet, connectors or moderation permission.
func (h *HTTPHandler) Enable420ID(g *appgateway.Gateway) error {
	if h == nil || g == nil || g.App.ID != "420mail" || g.App.Origin != "https://420mail.420integrated.org" {
		return ErrUnauthorized
	}
	h.Account420 = g
	return nil
}
func allow420IDMailbox(r *http.Request) bool {
	return r.Method == http.MethodGet && r.URL.Path == "/v1/inbox" ||
		r.Method == http.MethodPost && r.URL.Path == "/v1/messages"
}
func (h HTTPHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, reefermail.ProviderPath) || r.URL.Path == reefermail.PreferencePath {
		if h.ReeferMail == nil {
			http.Error(w, "unavailable", 503)
			return
		}
		h.ReeferMail.ServeHTTP(w, r)
		return
	}
	if r.URL.Path == "/v1/shutterbud/notification" {
		if h.ShutterBudNotice == nil {
			w.WriteHeader(503)
			return
		}
		h.ShutterBudNotice.ServeHTTP(w, r)
		return
	}
	if r.URL.Path == "/v1/bnb/communication" {
		h.bnb(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/v1/onboarding/") {
		if h.Onboarding == nil {
			writeError(w, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "mail onboarding unavailable")
			return
		}
		h.onboarding(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/v1/connectors/webhooks/") {
		if h.Connectors == nil {
			writeError(w, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "mail connectors unavailable")
			return
		}
		h.connectorWebhook(w, r)
		return
	}
	if h.Service == nil || h.Authenticate == nil {
		writeError(w, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "mail service unavailable")
		return
	}
	actor, err := h.Authenticate(r)
	// Legacy authentication is always authoritative when supplied. A
	// 420ID app-only cookie may access the *separate* personal mailbox
	// subject only at the two explicitly approved off-chain routes.
	if (err != nil || strings.TrimSpace(actor) == "") && h.Account420 != nil &&
		strings.TrimSpace(r.Header.Get("Authorization")) == "" && allow420IDMailbox(r) {
		if subject, e := h.Account420.Current(r.Context(), r); e == nil {
			actor = "420id:" + subject
			err = nil
		}
	}
	if err != nil || strings.TrimSpace(actor) == "" {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}
	switch {
	case r.Method == http.MethodPost && r.URL.Path == "/v1/messages":
		h.send(w, r, actor)
	case r.Method == http.MethodGet && r.URL.Path == "/v1/inbox":
		h.inbox(w, r, actor)
	case r.Method == http.MethodGet && r.URL.Path == "/v1/integrations/inbox":
		h.integrationsInbox(w, r, actor)
	case r.Method == http.MethodGet && r.URL.Path == "/v1/integrations/identity":
		h.crossPlatformIdentity(w, r, actor)
	case r.URL.Path == "/v1/labels" || strings.HasPrefix(r.URL.Path, "/v1/labels/"):
		h.labels(w, r, actor)
	case r.URL.Path == "/v1/custom-folders" || strings.HasPrefix(r.URL.Path, "/v1/custom-folders/"):
		h.customFolders(w, r, actor)
	case r.URL.Path == "/v1/organization/bulk":
		h.bulkOrganization(w, r, actor)
	case r.URL.Path == "/v1/search":
		h.search(w, r, actor)
	case r.URL.Path == "/v1/rules" || strings.HasPrefix(r.URL.Path, "/v1/rules/"):
		h.rules(w, r, actor)
	case r.URL.Path == "/v1/trust/entries" || strings.HasPrefix(r.URL.Path, "/v1/trust/entries/") || r.URL.Path == "/v1/trust/settings":
		h.trust(w, r, actor)
	case r.URL.Path == "/v1/quarantine" || strings.HasPrefix(r.URL.Path, "/v1/quarantine/") || strings.HasPrefix(r.URL.Path, "/v1/reputation/"):
		h.protection(w, r, actor)
	case r.URL.Path == "/v1/conversations" || strings.HasPrefix(r.URL.Path, "/v1/conversations/"):
		h.conversations(w, r, actor)
	case r.URL.Path == "/v1/outbox" || strings.HasPrefix(r.URL.Path, "/v1/outbox/"):
		h.outbox(w, r, actor)
	case r.URL.Path == "/v1/security" || strings.HasPrefix(r.URL.Path, "/v1/security/"):
		h.security(w, r, actor)
	case r.URL.Path == "/v1/wallet/actions" || r.URL.Path == "/v1/wallet/verifications":
		h.walletActions(w, r, actor)
	case r.URL.Path == "/v1/connectors/providers" || r.URL.Path == "/v1/connectors/link" || r.URL.Path == "/v1/connectors/unlink" || r.URL.Path == "/v1/connectors/pull" || r.URL.Path == "/v1/connectors/push":
		h.connectors(w, r, actor)
	case r.URL.Path == "/v1/connectors/discord/sync":
		h.discordSync(w, r, actor)
	case r.URL.Path == "/v1/connectors/telegram/sync":
		h.telegramSync(w, r, actor)
	case r.URL.Path == "/v1/connectors/discord/deliver":
		h.discordDeliver(w, r, actor)
	case r.URL.Path == "/v1/connectors/telegram/deliver":
		h.telegramDeliver(w, r, actor)
	case r.URL.Path == "/v1/connectors/discord/wallet/challenge" || r.URL.Path == "/v1/connectors/discord/wallet/verify":
		h.discordWallet(w, r, actor)
	case r.URL.Path == "/v1/connectors/signal/boundary":
		h.signalBoundary(w, r, actor)
	case r.URL.Path == "/v1/connectors/signal/share":
		h.signalShare(w, r, actor)
	case r.URL.Path == "/v1/connectors/signal/deep-sync/status":
		h.signalDeepSyncStatus(w, r, actor)
	case r.URL.Path == "/v1/drafts" || strings.HasPrefix(r.URL.Path, "/v1/drafts/"):
		h.drafts(w, r, actor)
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/v1/mailboxes/"):
		h.mailbox(w, r, actor)
	case strings.HasPrefix(r.URL.Path, "/v1/messages/"):
		h.message(w, r, actor)
	default:
		writeError(w, http.StatusNotFound, "NOT_FOUND", "route not found")
	}
}

func (h HTTPHandler) onboarding(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		return
	}
	defer r.Body.Close()
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, MaxOnboardingCredentialBytes+4096))
	dec.DisallowUnknownFields()
	var (
		result OnboardingResult
		err    error
	)
	switch r.URL.Path {
	case "/v1/onboarding/google":
		var req GoogleOnboardingRequest
		if err = dec.Decode(&req); err == nil {
			result, err = h.Onboarding.Google(r.Context(), req)
		}
	case "/v1/onboarding/apple":
		var req AppleOnboardingRequest
		if err = dec.Decode(&req); err == nil {
			result, err = h.Onboarding.Apple(r.Context(), req)
		}
	case "/v1/onboarding/passkey":
		var req PasskeyOnboardingRequest
		if err = dec.Decode(&req); err == nil {
			result, err = h.Onboarding.Passkey(r.Context(), req)
		}
	case "/v1/onboarding/wallet":
		var req WalletOnboardingRequest
		if err = dec.Decode(&req); err == nil {
			result, err = h.Onboarding.ExistingWallet(r.Context(), req)
		}
	default:
		writeError(w, http.StatusNotFound, "NOT_FOUND", "route not found")
		return
	}
	if err != nil {
		var syntaxErr *json.SyntaxError
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &syntaxErr) || errors.As(err, &maxBytesErr) || strings.Contains(err.Error(), "json: unknown field") || errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid JSON request")
			return
		}
		if errors.Is(err, ErrInvalidInput) {
			writeServiceError(w, err)
			return
		}
		if errors.Is(err, ErrOnboardingInvalidResult) {
			writeError(w, http.StatusBadGateway, "DEPENDENCY_FAILURE", "wallet/identity onboarding authority returned an invalid result")
			return
		}
		if strings.Contains(err.Error(), "invalid JSON") {
			writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid JSON request")
			return
		}
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h HTTPHandler) signalDeepSyncStatus(w http.ResponseWriter, r *http.Request, actor string) {
	if strings.TrimSpace(actor) == "" {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		return
	}
	status := CanonicalSignalDeepSyncStatus()
	if err := validateSignalDeepSyncStatus(status); err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "signal deep-sync gate invalid")
		return
	}
	writeJSON(w, http.StatusOK, status)
}

func (h HTTPHandler) signalShare(w http.ResponseWriter, r *http.Request, actor string) {
	if h.SignalShare == nil {
		writeError(w, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "signal share unavailable")
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		return
	}
	var req SignalShareRequest
	if !decodeStrictJSON(w, r, MaxBodyBytes+MaxSignalShareNoteBytes+8192, &req) {
		return
	}
	out, err := h.SignalShare.Deliver(r.Context(), actor, req)
	if err != nil {
		if errors.Is(err, ErrSignalShareInvalidResult) {
			writeError(w, http.StatusBadGateway, "DEPENDENCY_FAILURE", "signal share authority returned an invalid result")
			return
		}
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (h HTTPHandler) signalBoundary(w http.ResponseWriter, r *http.Request, actor string) {
	if strings.TrimSpace(actor) == "" {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		return
	}
	boundary := CanonicalSignalIntegrationBoundary()
	if err := validateSignalIntegrationBoundary(boundary); err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "signal integration boundary invalid")
		return
	}
	writeJSON(w, http.StatusOK, boundary)
}

func (h HTTPHandler) discordWallet(w http.ResponseWriter, r *http.Request, actor string) {
	if h.DiscordWallet == nil {
		writeError(w, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "discord wallet verification unavailable")
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		return
	}
	switch r.URL.Path {
	case "/v1/connectors/discord/wallet/challenge":
		var req DiscordWalletChallengeRequest
		if !decodeStrictJSON(w, r, MaxWalletVerificationBytes+4096, &req) {
			return
		}
		out, err := h.DiscordWallet.Challenge(r.Context(), actor, req)
		if err != nil {
			writeDiscordWalletError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	case "/v1/connectors/discord/wallet/verify":
		var req DiscordWalletVerificationRequest
		if !decodeStrictJSON(w, r, MaxWalletVerificationBytes+4096, &req) {
			return
		}
		out, err := h.DiscordWallet.Verify(r.Context(), actor, req)
		if err != nil {
			writeDiscordWalletError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	default:
		writeError(w, http.StatusNotFound, "NOT_FOUND", "route not found")
	}
}

func writeDiscordWalletError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrDiscordWalletConflict):
		writeError(w, http.StatusConflict, "DISCORD_WALLET_CONFLICT", err.Error())
	case errors.Is(err, ErrWalletInvalidResult):
		writeError(w, http.StatusBadGateway, "DEPENDENCY_FAILURE", "wallet verification authority returned an invalid result")
	default:
		writeConnectorError(w, err)
	}
}

func (h HTTPHandler) telegramDeliver(w http.ResponseWriter, r *http.Request, actor string) {
	if h.TelegramDelivery == nil {
		writeError(w, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "telegram delivery unavailable")
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		return
	}
	var req TelegramDeliveryRequest
	if !decodeStrictJSON(w, r, MaxTelegramDeliveryContentBytes+8192, &req) {
		return
	}
	out, err := h.TelegramDelivery.Deliver(r.Context(), actor, req)
	if err != nil {
		switch {
		case errors.Is(err, ErrTelegramDeliveryConflict):
			writeError(w, http.StatusConflict, "TELEGRAM_DELIVERY_CONFLICT", err.Error())
		case errors.Is(err, ErrTelegramInvalidResult):
			writeError(w, http.StatusBadGateway, "DEPENDENCY_FAILURE", "telegram delivery authority returned an invalid result")
		default:
			writeConnectorError(w, err)
		}
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (h HTTPHandler) discordDeliver(w http.ResponseWriter, r *http.Request, actor string) {
	if h.DiscordDelivery == nil {
		writeError(w, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "discord delivery unavailable")
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		return
	}
	var req DiscordDeliveryRequest
	if !decodeStrictJSON(w, r, MaxDiscordDeliveryContentBytes+8192, &req) {
		return
	}
	out, err := h.DiscordDelivery.Deliver(r.Context(), actor, req)
	if err != nil {
		switch {
		case errors.Is(err, ErrDiscordDeliveryConflict):
			writeError(w, http.StatusConflict, "DISCORD_DELIVERY_CONFLICT", err.Error())
		case errors.Is(err, ErrDiscordInvalidResult):
			writeError(w, http.StatusBadGateway, "DEPENDENCY_FAILURE", "discord delivery authority returned an invalid result")
		default:
			writeConnectorError(w, err)
		}
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (h HTTPHandler) telegramSync(w http.ResponseWriter, r *http.Request, actor string) {
	if h.TelegramSync == nil {
		writeError(w, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "telegram sync unavailable")
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		return
	}
	var req struct {
		ConnectionID string `json:"connection_id"`
	}
	if !decodeStrictJSON(w, r, 4096, &req) {
		return
	}
	out, err := h.TelegramSync.Sync(r.Context(), actor, req.ConnectionID)
	if err != nil {
		switch {
		case errors.Is(err, ErrTelegramSyncConflict):
			writeError(w, http.StatusConflict, "TELEGRAM_SYNC_CONFLICT", err.Error())
		case errors.Is(err, ErrTelegramInvalidResult):
			writeError(w, http.StatusBadGateway, "DEPENDENCY_FAILURE", "telegram sync authority returned an invalid result")
		default:
			writeConnectorError(w, err)
		}
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (h HTTPHandler) discordSync(w http.ResponseWriter, r *http.Request, actor string) {
	if h.DiscordSync == nil {
		writeError(w, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "discord sync unavailable")
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		return
	}
	var req struct {
		ConnectionID string `json:"connection_id"`
	}
	if !decodeStrictJSON(w, r, 4096, &req) {
		return
	}
	out, err := h.DiscordSync.Sync(r.Context(), actor, req.ConnectionID)
	if err != nil {
		switch {
		case errors.Is(err, ErrDiscordSyncConflict):
			writeError(w, http.StatusConflict, "DISCORD_SYNC_CONFLICT", err.Error())
		case errors.Is(err, ErrDiscordInvalidResult):
			writeError(w, http.StatusBadGateway, "DEPENDENCY_FAILURE", "discord sync authority returned an invalid result")
		default:
			writeConnectorError(w, err)
		}
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (h HTTPHandler) connectors(w http.ResponseWriter, r *http.Request, actor string) {
	if h.Connectors == nil {
		writeError(w, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "mail connectors unavailable")
		return
	}
	switch r.URL.Path {
	case "/v1/connectors/providers":
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
			return
		}
		writeJSON(w, http.StatusOK, h.Connectors.Providers())
	case "/v1/connectors/link":
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
			return
		}
		var req ConnectorLinkRequest
		if !decodeStrictJSON(w, r, MaxConnectorOpaqueBytes+4096, &req) {
			return
		}
		out, err := h.Connectors.Link(r.Context(), actor, req)
		if err != nil {
			writeConnectorError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	case "/v1/connectors/unlink":
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
			return
		}
		var req struct {
			Provider     string `json:"provider"`
			ConnectionID string `json:"connection_id"`
		}
		if !decodeStrictJSON(w, r, 4096, &req) {
			return
		}
		if err := h.Connectors.Unlink(r.Context(), actor, req.Provider, req.ConnectionID); err != nil {
			writeConnectorError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	case "/v1/connectors/pull":
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
			return
		}
		var req ConnectorPullRequest
		if !decodeStrictJSON(w, r, MaxConnectorOpaqueBytes+4096, &req) {
			return
		}
		out, err := h.Connectors.Pull(r.Context(), actor, req)
		if err != nil {
			writeConnectorError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	case "/v1/connectors/push":
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
			return
		}
		var req ConnectorPushRequest
		if !decodeStrictJSON(w, r, MaxConnectorPayloadBytes+8192, &req) {
			return
		}
		out, err := h.Connectors.Push(r.Context(), actor, req)
		if err != nil {
			writeConnectorError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	default:
		writeError(w, http.StatusNotFound, "NOT_FOUND", "route not found")
	}
}

func (h HTTPHandler) connectorWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		return
	}
	provider := strings.Trim(strings.TrimPrefix(r.URL.Path, "/v1/connectors/webhooks/"), "/")
	if provider == "" || strings.Contains(provider, "/") {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "route not found")
		return
	}
	defer r.Body.Close()
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxConnectorPayloadBytes))
	if err != nil || len(body) == 0 {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid connector webhook")
		return
	}
	headers := make(map[string]string, len(r.Header))
	for key, values := range r.Header {
		if len(values) > 0 {
			headers[strings.ToLower(key)] = values[0]
		}
	}
	out, err := h.Connectors.VerifyWebhook(r.Context(), ConnectorWebhookRequest{
		Provider: provider,
		Headers:  headers,
		Payload:  string(body),
	})
	if err != nil {
		writeConnectorError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func writeConnectorError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
	case errors.Is(err, ErrUnauthorized):
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", err.Error())
	case errors.Is(err, ErrConnectorNotFound):
		writeError(w, http.StatusNotFound, "CONNECTOR_NOT_FOUND", err.Error())
	case errors.Is(err, ErrConnectorUnsupported):
		writeError(w, http.StatusConflict, "CONNECTOR_UNSUPPORTED", err.Error())
	case errors.Is(err, ErrConnectorConflict):
		writeError(w, http.StatusConflict, "CONNECTOR_CONFLICT", err.Error())
	case errors.Is(err, ErrConnectorInvalidResult):
		writeError(w, http.StatusBadGateway, "DEPENDENCY_FAILURE", "connector authority returned an invalid result")
	default:
		writeServiceError(w, err)
	}
}

func (h HTTPHandler) walletActions(w http.ResponseWriter, r *http.Request, actor string) {
	if h.WalletActions == nil {
		writeError(w, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "mail wallet actions unavailable")
		return
	}
	switch r.URL.Path {
	case "/v1/wallet/actions":
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
			return
		}
		var req WalletActionRequest
		if !decodeStrictJSON(w, r, MaxWalletCalldataBytes+8192, &req) {
			return
		}
		out, err := h.WalletActions.Prepare(r.Context(), actor, req)
		if err != nil {
			if errors.Is(err, ErrWalletInvalidResult) {
				writeError(w, http.StatusBadGateway, "DEPENDENCY_FAILURE", "wallet action authority returned an invalid result")
				return
			}
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	case "/v1/wallet/verifications":
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
			return
		}
		var req WalletVerificationRequest
		if !decodeStrictJSON(w, r, MaxWalletVerificationBytes+4096, &req) {
			return
		}
		out, err := h.WalletActions.Verify(r.Context(), actor, req)
		if err != nil {
			if errors.Is(err, ErrWalletInvalidResult) {
				writeError(w, http.StatusBadGateway, "DEPENDENCY_FAILURE", "wallet verification authority returned an invalid result")
				return
			}
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, out)
	default:
		writeError(w, http.StatusNotFound, "NOT_FOUND", "route not found")
	}
}

func (h HTTPHandler) security(w http.ResponseWriter, r *http.Request, actor string) {
	if h.Security == nil {
		writeError(w, http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", "mail security unavailable")
		return
	}
	if r.URL.Path == "/v1/security" {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
			return
		}
		state, err := h.Security.Snapshot(r.Context(), actor)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, state)
		return
	}
	if r.URL.Path == "/v1/security/passkeys" {
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
			return
		}
		var req PasskeyEnrollmentRequest
		if !decodeStrictJSON(w, r, MaxSecurityProofBytes+4096, &req) {
			return
		}
		state, err := h.Security.EnrollPasskey(r.Context(), actor, req)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, state)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/v1/security/passkeys/") {
		id := strings.Trim(strings.TrimPrefix(r.URL.Path, "/v1/security/passkeys/"), "/")
		if id == "" || strings.Contains(id, "/") {
			writeError(w, http.StatusNotFound, "NOT_FOUND", "route not found")
			return
		}
		if r.Method != http.MethodDelete {
			writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
			return
		}
		state, err := h.Security.RevokePasskey(r.Context(), actor, id)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, state)
		return
	}
	if r.URL.Path == "/v1/security/devices" {
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
			return
		}
		var req DeviceEnrollmentRequest
		if !decodeStrictJSON(w, r, MaxSecurityProofBytes+4096, &req) {
			return
		}
		state, err := h.Security.EnrollDevice(r.Context(), actor, req)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, state)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/v1/security/devices/") {
		id := strings.Trim(strings.TrimPrefix(r.URL.Path, "/v1/security/devices/"), "/")
		if id == "" || strings.Contains(id, "/") {
			writeError(w, http.StatusNotFound, "NOT_FOUND", "route not found")
			return
		}
		if r.Method != http.MethodDelete {
			writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
			return
		}
		state, err := h.Security.RevokeDevice(r.Context(), actor, id)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, state)
		return
	}
	if r.URL.Path == "/v1/security/recovery" {
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
			return
		}
		var req RecoveryRequest
		if !decodeStrictJSON(w, r, 16<<10, &req) {
			return
		}
		state, err := h.Security.Recovery(r.Context(), actor, req)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, state)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/v1/security/sessions/") {
		rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/v1/security/sessions/"), "/")
		parts := strings.Split(rest, "/")
		if len(parts) != 2 || parts[0] == "" || parts[1] != "revoke" || r.Method != http.MethodPost {
			writeError(w, http.StatusNotFound, "NOT_FOUND", "route not found")
			return
		}
		state, err := h.Security.RevokeSession(r.Context(), actor, parts[0])
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, state)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/v1/security/alerts/") {
		rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/v1/security/alerts/"), "/")
		parts := strings.Split(rest, "/")
		if len(parts) != 2 || parts[0] == "" || parts[1] != "ack" || r.Method != http.MethodPost {
			writeError(w, http.StatusNotFound, "NOT_FOUND", "route not found")
			return
		}
		state, err := h.Security.AcknowledgeAlert(r.Context(), actor, parts[0])
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, state)
		return
	}
	writeError(w, http.StatusNotFound, "NOT_FOUND", "route not found")
}

func decodeStrictJSON(w http.ResponseWriter, r *http.Request, limit int64, out any) bool {
	defer r.Body.Close()
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	dec.DisallowUnknownFields()
	if err := dec.Decode(out); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid JSON request")
		return false
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid JSON request")
		return false
	}
	return true
}

func (h HTTPHandler) send(w http.ResponseWriter, r *http.Request, actor string) {
	defer r.Body.Close()
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, MaxBodyBytes+4096))
	dec.DisallowUnknownFields()
	var req SendRequest
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid JSON request")
		return
	}
	msg, err := h.Service.Send(r.Context(), actor, req)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, msg)
}

func (h HTTPHandler) crossPlatformIdentity(w http.ResponseWriter, r *http.Request, actor string) {
	out, err := h.Service.CrossPlatformIdentity(r.Context(), actor)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (h HTTPHandler) integrationsInbox(w http.ResponseWriter, r *http.Request, actor string) {
	limit := DefaultPageSize
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			limit = n
		}
	}
	page, err := h.Service.IntegrationsInboxFiltered(r.Context(), actor, IntegrationInboxFilter{Source: r.URL.Query().Get("source")}, r.URL.Query().Get("cursor"), limit)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, page)
}

func (h HTTPHandler) inbox(w http.ResponseWriter, r *http.Request, actor string) {
	limit := DefaultPageSize
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			limit = n
		}
	}
	page, err := h.Service.Inbox(r.Context(), actor, r.URL.Query().Get("cursor"), limit)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, page)
}

func (h HTTPHandler) mailbox(w http.ResponseWriter, r *http.Request, actor string) {
	folder := MailboxFolder(strings.ToUpper(strings.Trim(strings.TrimPrefix(r.URL.Path, "/v1/mailboxes/"), "/")))
	limit := DefaultPageSize
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			limit = n
		}
	}
	page, err := h.Service.Mailbox(r.Context(), actor, folder, r.URL.Query().Get("cursor"), limit)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, page)
}

func (h HTTPHandler) labels(w http.ResponseWriter, r *http.Request, actor string) {
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/v1/labels"), "/")
	if rest == "" {
		switch r.Method {
		case http.MethodGet:
			labels, err := h.Service.ListLabels(r.Context(), actor)
			if err != nil {
				writeServiceError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, labels)
		case http.MethodPost:
			defer r.Body.Close()
			var req struct {
				Name string `json:"name"`
			}
			dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10))
			dec.DisallowUnknownFields()
			if err := dec.Decode(&req); err != nil {
				writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid JSON request")
				return
			}
			label, err := h.Service.CreateLabel(r.Context(), actor, req.Name)
			if err != nil {
				writeServiceError(w, err)
				return
			}
			writeJSON(w, http.StatusCreated, label)
		default:
			writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		}
		return
	}
	parts := strings.Split(rest, "/")
	if len(parts) == 1 && r.Method == http.MethodDelete {
		if err := h.Service.DeleteLabel(r.Context(), actor, parts[0]); err != nil {
			writeServiceError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if len(parts) == 2 && parts[1] == "messages" && r.Method == http.MethodGet {
		page, err := h.Service.MessagesByLabel(r.Context(), actor, parts[0], r.URL.Query().Get("cursor"), parseLimit(r))
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, page)
		return
	}
	writeError(w, http.StatusNotFound, "NOT_FOUND", "route not found")
}

func (h HTTPHandler) customFolders(w http.ResponseWriter, r *http.Request, actor string) {
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/v1/custom-folders"), "/")
	if rest == "" {
		switch r.Method {
		case http.MethodGet:
			folders, err := h.Service.ListCustomFolders(r.Context(), actor)
			if err != nil {
				writeServiceError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, folders)
		case http.MethodPost:
			defer r.Body.Close()
			var req struct {
				Name string `json:"name"`
			}
			dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10))
			dec.DisallowUnknownFields()
			if err := dec.Decode(&req); err != nil {
				writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid JSON request")
				return
			}
			folder, err := h.Service.CreateCustomFolder(r.Context(), actor, req.Name)
			if err != nil {
				writeServiceError(w, err)
				return
			}
			writeJSON(w, http.StatusCreated, folder)
		default:
			writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		}
		return
	}
	parts := strings.Split(rest, "/")
	if len(parts) == 1 && r.Method == http.MethodDelete {
		if err := h.Service.DeleteCustomFolder(r.Context(), actor, parts[0]); err != nil {
			writeServiceError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if len(parts) == 2 && parts[1] == "messages" && r.Method == http.MethodGet {
		page, err := h.Service.MessagesByCustomFolder(r.Context(), actor, parts[0], r.URL.Query().Get("cursor"), parseLimit(r))
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, page)
		return
	}
	writeError(w, http.StatusNotFound, "NOT_FOUND", "route not found")
}

func (h HTTPHandler) outbox(w http.ResponseWriter, r *http.Request, actor string) {
	if r.URL.Path == "/v1/outbox" {
		switch r.Method {
		case http.MethodGet:
			items, err := h.Service.ListOutbox(r.Context(), actor)
			if err != nil {
				writeServiceError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, items)
		case http.MethodPost:
			defer r.Body.Close()
			dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, MaxBodyBytes+4096))
			dec.DisallowUnknownFields()
			var req SendRequest
			if err := dec.Decode(&req); err != nil {
				writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid JSON request")
				return
			}
			delivery, err := h.Service.QueueDelivery(r.Context(), actor, req)
			if err != nil {
				writeServiceError(w, err)
				return
			}
			writeJSON(w, http.StatusCreated, delivery)
		default:
			writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		}
		return
	}
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/v1/outbox/"), "/")
	parts := strings.Split(rest, "/")
	if len(parts) == 1 && r.Method == http.MethodGet {
		delivery, err := h.Service.GetDelivery(r.Context(), actor, parts[0])
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, delivery)
		return
	}
	if len(parts) != 2 || r.Method != http.MethodPost {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "route not found")
		return
	}
	var (
		delivery Delivery
		err      error
	)
	switch parts[1] {
	case "process":
		delivery, err = h.Service.ProcessDelivery(r.Context(), actor, parts[0])
	case "retry":
		delivery, err = h.Service.RetryDelivery(r.Context(), actor, parts[0])
	case "cancel":
		delivery, err = h.Service.CancelDelivery(r.Context(), actor, parts[0])
	default:
		writeError(w, http.StatusNotFound, "NOT_FOUND", "route not found")
		return
	}
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, delivery)
}

func (h HTTPHandler) drafts(w http.ResponseWriter, r *http.Request, actor string) {
	if r.URL.Path == "/v1/drafts" {
		switch r.Method {
		case http.MethodGet:
			items, err := h.Service.ListDrafts(r.Context(), actor)
			if err != nil {
				writeServiceError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, items)
		case http.MethodPost:
			defer r.Body.Close()
			dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, MaxBodyBytes+8192))
			dec.DisallowUnknownFields()
			var input DraftCreateRequest
			if err := dec.Decode(&input); err != nil {
				writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid JSON request")
				return
			}
			view, err := h.Service.CreateDraft(r.Context(), actor, input)
			if err != nil {
				writeServiceError(w, err)
				return
			}
			writeJSON(w, http.StatusCreated, view)
		default:
			writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		}
		return
	}
	id := strings.Trim(strings.TrimPrefix(r.URL.Path, "/v1/drafts/"), "/")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "route not found")
		return
	}
	switch r.Method {
	case http.MethodGet:
		view, err := h.Service.GetDraft(r.Context(), actor, id)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, view)
	case http.MethodPut:
		defer r.Body.Close()
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, MaxBodyBytes+8192))
		dec.DisallowUnknownFields()
		var input DraftSaveRequest
		if err := dec.Decode(&input); err != nil {
			writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid JSON request")
			return
		}
		view, err := h.Service.SaveDraft(r.Context(), actor, id, input)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, view)
	case http.MethodDelete:
		raw := r.URL.Query().Get("expected_version")
		version, err := strconv.ParseUint(raw, 10, 32)
		if err != nil || version == 0 {
			writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "expected_version is required")
			return
		}
		if err := h.Service.DiscardDraft(r.Context(), actor, id, uint32(version)); err != nil {
			writeServiceError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
	}
}

func (h HTTPHandler) conversations(w http.ResponseWriter, r *http.Request, actor string) {
	if r.URL.Path == "/v1/conversations" {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
			return
		}
		items, err := h.Service.ListConversations(r.Context(), actor)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, items)
		return
	}
	id := strings.Trim(strings.TrimPrefix(r.URL.Path, "/v1/conversations/"), "/")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "route not found")
		return
	}
	switch r.Method {
	case http.MethodGet:
		view, err := h.Service.GetConversation(r.Context(), actor, id)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, view)
	case http.MethodPatch:
		defer r.Body.Close()
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10))
		dec.DisallowUnknownFields()
		var update ConversationUpdate
		if err := dec.Decode(&update); err != nil {
			writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid JSON request")
			return
		}
		state, err := h.Service.UpdateConversation(r.Context(), actor, id, update)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, state)
	default:
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
	}
}

func (h HTTPHandler) protection(w http.ResponseWriter, r *http.Request, actor string) {
	if r.URL.Path == "/v1/quarantine" {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
			return
		}
		records, err := h.Service.ListQuarantine(r.Context(), actor)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, records)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/v1/quarantine/") {
		rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/v1/quarantine/"), "/")
		parts := strings.Split(rest, "/")
		if len(parts) == 2 && parts[1] == "release" && r.Method == http.MethodPost {
			state, err := h.Service.ReleaseQuarantine(r.Context(), actor, parts[0])
			if err != nil {
				writeServiceError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, state)
			return
		}
		writeError(w, http.StatusNotFound, "NOT_FOUND", "route not found")
		return
	}
	if strings.HasPrefix(r.URL.Path, "/v1/reputation/") {
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
			return
		}
		sender := strings.Trim(strings.TrimPrefix(r.URL.Path, "/v1/reputation/"), "/")
		if sender == "" || strings.Contains(sender, "/") {
			writeError(w, http.StatusNotFound, "NOT_FOUND", "route not found")
			return
		}
		rep, err := h.Service.GetSenderReputation(r.Context(), actor, sender)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, rep)
		return
	}
	writeError(w, http.StatusNotFound, "NOT_FOUND", "route not found")
}

func (h HTTPHandler) trust(w http.ResponseWriter, r *http.Request, actor string) {
	if r.URL.Path == "/v1/trust/settings" {
		switch r.Method {
		case http.MethodGet:
			settings, err := h.Service.GetTrustSettings(r.Context(), actor)
			if err != nil {
				writeServiceError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, settings)
		case http.MethodPut:
			defer r.Body.Close()
			dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
			dec.DisallowUnknownFields()
			var input TrustSettingsInput
			if err := dec.Decode(&input); err != nil {
				writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid JSON request")
				return
			}
			settings, err := h.Service.UpdateTrustSettings(r.Context(), actor, input.RequireTrusted)
			if err != nil {
				writeServiceError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, settings)
		default:
			writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		}
		return
	}

	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/v1/trust/entries"), "/")
	if rest == "" {
		switch r.Method {
		case http.MethodGet:
			entries, err := h.Service.ListTrustEntries(r.Context(), actor)
			if err != nil {
				writeServiceError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, entries)
		case http.MethodPut:
			defer r.Body.Close()
			dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
			dec.DisallowUnknownFields()
			var input TrustEntryInput
			if err := dec.Decode(&input); err != nil {
				writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid JSON request")
				return
			}
			entry, err := h.Service.PutTrustEntry(r.Context(), actor, input.Kind, input.Value, input.Disposition)
			if err != nil {
				writeServiceError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, entry)
		default:
			writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		}
		return
	}
	if strings.Contains(rest, "/") {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "route not found")
		return
	}
	if r.Method != http.MethodDelete {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		return
	}
	if err := h.Service.DeleteTrustEntry(r.Context(), actor, rest); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h HTTPHandler) rules(w http.ResponseWriter, r *http.Request, actor string) {
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/v1/rules"), "/")
	if rest == "" {
		switch r.Method {
		case http.MethodGet:
			rules, err := h.Service.ListRules(r.Context(), actor)
			if err != nil {
				writeServiceError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, rules)
		case http.MethodPost:
			defer r.Body.Close()
			dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<10))
			dec.DisallowUnknownFields()
			var input RuleInput
			if err := dec.Decode(&input); err != nil {
				writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid JSON request")
				return
			}
			rule, err := h.Service.CreateRule(r.Context(), actor, input)
			if err != nil {
				writeServiceError(w, err)
				return
			}
			writeJSON(w, http.StatusCreated, rule)
		default:
			writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		}
		return
	}
	if strings.Contains(rest, "/") {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "route not found")
		return
	}
	switch r.Method {
	case http.MethodPut:
		defer r.Body.Close()
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<10))
		dec.DisallowUnknownFields()
		var input RuleInput
		if err := dec.Decode(&input); err != nil {
			writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid JSON request")
			return
		}
		rule, err := h.Service.UpdateRule(r.Context(), actor, rest, input)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, rule)
	case http.MethodDelete:
		if err := h.Service.DeleteRule(r.Context(), actor, rest); err != nil {
			writeServiceError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
	}
}

func (h HTTPHandler) search(w http.ResponseWriter, r *http.Request, actor string) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		return
	}
	defer r.Body.Close()
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<10))
	dec.DisallowUnknownFields()
	var req SearchRequest
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid JSON request")
		return
	}
	out, err := h.Service.SearchMailbox(r.Context(), actor, req)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (h HTTPHandler) bulkOrganization(w http.ResponseWriter, r *http.Request, actor string) {
	if r.Method != http.MethodPatch {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		return
	}
	defer r.Body.Close()
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	dec.DisallowUnknownFields()
	var req BulkOrganizationRequest
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid JSON request")
		return
	}
	out, err := h.Service.BulkUpdateOrganization(r.Context(), actor, req)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func parseLimit(r *http.Request) int {
	limit := DefaultPageSize
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			limit = n
		}
	}
	return limit
}

func (h HTTPHandler) message(w http.ResponseWriter, r *http.Request, actor string) {
	rest := strings.TrimPrefix(r.URL.Path, "/v1/messages/")
	parts := strings.Split(strings.Trim(rest, "/"), "/")
	if len(parts) == 1 && r.Method == http.MethodGet {
		body, msg, err := h.Service.ReadBody(r.Context(), actor, parts[0])
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, struct {
			Message Message `json:"message"`
			Body    string  `json:"body"`
		}{Message: msg, Body: string(body)})
		return
	}
	if len(parts) == 2 && parts[1] == "reply" && r.Method == http.MethodPost {
		defer r.Body.Close()
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, MaxBodyBytes+4096))
		dec.DisallowUnknownFields()
		var input ReplyRequest
		if err := dec.Decode(&input); err != nil {
			writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid JSON request")
			return
		}
		msg, err := h.Service.Reply(r.Context(), actor, parts[0], input)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, msg)
		return
	}
	if len(parts) == 2 && parts[1] == "abuse" && r.Method == http.MethodPost {
		defer r.Body.Close()
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10))
		dec.DisallowUnknownFields()
		var input AbuseReportInput
		if err := dec.Decode(&input); err != nil {
			writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid JSON request")
			return
		}
		report, err := h.Service.ReportAbuse(r.Context(), actor, parts[0], input.Kind)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, report)
		return
	}
	if len(parts) == 2 && parts[1] == "read" && r.Method == http.MethodPost {
		msg, err := h.Service.MarkRead(r.Context(), actor, parts[0])
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, msg)
		return
	}
	if len(parts) == 2 && parts[1] == "unread" && r.Method == http.MethodPost {
		state, err := h.Service.MarkUnread(r.Context(), actor, parts[0])
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, state)
		return
	}
	if len(parts) == 2 && parts[1] == "mailbox" && r.Method == http.MethodGet {
		state, err := h.Service.GetMailboxState(r.Context(), actor, parts[0])
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, state)
		return
	}
	if len(parts) == 2 && parts[1] == "mailbox" && r.Method == http.MethodPatch {
		defer r.Body.Close()
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
		dec.DisallowUnknownFields()
		var update MailboxUpdate
		if err := dec.Decode(&update); err != nil {
			writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid JSON request")
			return
		}
		state, err := h.Service.UpdateMailbox(r.Context(), actor, parts[0], update)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, state)
		return
	}
	if len(parts) == 2 && parts[1] == "organization" && r.Method == http.MethodPatch {
		defer r.Body.Close()
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
		dec.DisallowUnknownFields()
		var update OrganizationUpdate
		if err := dec.Decode(&update); err != nil {
			writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid JSON request")
			return
		}
		state, err := h.Service.UpdateOrganization(r.Context(), actor, parts[0], update)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, state)
		return
	}
	if len(parts) == 2 && parts[1] == "restore" && r.Method == http.MethodPost {
		state, err := h.Service.RestoreFromTrash(r.Context(), actor, parts[0])
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, state)
		return
	}
	if len(parts) == 1 && r.Method == http.MethodDelete {
		if err := h.Service.PermanentlyDelete(r.Context(), actor, parts[0]); err != nil {
			writeServiceError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeError(w, http.StatusNotFound, "NOT_FOUND", "route not found")
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrUnauthorized), errors.Is(err, ErrTrustRejected):
		writeError(w, http.StatusForbidden, "FORBIDDEN", err.Error())
	case errors.Is(err, ErrInvalidInput), errors.Is(err, ErrIdempotencyConflict):
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
	case errors.Is(err, ErrAbuseRateLimited):
		writeError(w, http.StatusTooManyRequests, "RATE_LIMITED", err.Error())
	case errors.Is(err, ErrInvalidTransition), errors.Is(err, ErrOrganizationConflict), errors.Is(err, ErrSystemLabelImmutable), errors.Is(err, ErrRuleConflict), errors.Is(err, ErrAbuseReportConflict), errors.Is(err, ErrQuarantineReview), errors.Is(err, ErrDraftConflict), errors.Is(err, ErrDeliveryConflict), errors.Is(err, ErrOutboxFull):
		writeError(w, http.StatusConflict, "CONFLICT", err.Error())
	case errors.Is(err, ErrDraftDeleteUnavailable):
		writeError(w, http.StatusServiceUnavailable, "DRAFT_DELETE_UNAVAILABLE", err.Error())
	case errors.Is(err, ErrNotFound):
		writeError(w, http.StatusNotFound, "NOT_FOUND", err.Error())
	default:
		writeError(w, http.StatusBadGateway, "DEPENDENCY_FAILURE", "mail dependency failed")
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]string{"code": code, "message": message})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	safe, err := sanitizeHTTPJSON(v)
	if err != nil {
		http.Error(w, "response encoding failed", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(safe)
}

var httpPrivateMetadataKeys = map[string]struct{}{
	"body_ref":            {},
	"body_digest":         {},
	"staging_body_ref":    {},
	"staging_body_digest": {},
	"request_fingerprint": {},
	"idempotency_key":     {},
}

func sanitizeHTTPJSON(v any) (any, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var out any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	stripPrivateHTTPMetadata(out)
	return out, nil
}

func stripPrivateHTTPMetadata(v any) {
	switch value := v.(type) {
	case map[string]any:
		for key := range httpPrivateMetadataKeys {
			delete(value, key)
		}
		for _, child := range value {
			stripPrivateHTTPMetadata(child)
		}
	case []any:
		for _, child := range value {
			stripPrivateHTTPMetadata(child)
		}
	}
}
