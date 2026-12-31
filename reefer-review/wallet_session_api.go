package reeferreview

import "time"

// WalletSessionProtocol identifies the independently configured app-session
// gateway. It is not a Wallet transaction, 420ID login or signing capability.
const WalletSessionProtocol = "reefer-wallet-session-v1"

type WalletSessionBegin struct {
	Wallet     string `json:"wallet"`
	Profile    string `json:"profile"`
	Kind       string `json:"kind"`
	Capability string `json:"capability"`
	ChainID    uint64 `json:"chain_id"`
}

type WalletSessionChallenge struct {
	ID        string    `json:"id"`
	Message   string    `json:"message"`
	ExpiresAt time.Time `json:"expires_at"`
}

type WalletSessionComplete struct {
	ChallengeID string `json:"challenge_id"`
	Signature   string `json:"signature"`
}

type WalletSessionGrant struct {
	Token        string    `json:"token"`
	Subject      string    `json:"subject"`
	Wallet       string    `json:"wallet"`
	Capabilities []string  `json:"capabilities"`
	ExpiresAt    time.Time `json:"expires_at"`
}

type WalletSessionToken struct {
	Token    string `json:"token"`
	Audience string `json:"audience"`
}

type WalletSessionConfig struct {
	Origin   string `json:"origin"`
	ChainID  uint64 `json:"chain_id"`
	Network  string `json:"network"`
	Protocol string `json:"protocol"`
}
