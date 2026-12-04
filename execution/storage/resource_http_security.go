package storage

import (
 "crypto/tls"
 "net"
 "net/http"
 "net/url"
 "strings"
)

// validResourceBearer accepts the RFC 6750 token alphabet, without whitespace.
func validResourceBearer(s string) bool {
 if s == "" { return false }
 padding := false
 for _, c := range s {
  if c == '=' { padding = true; continue }
  if padding || !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune("-._~+/", c)) { return false }
 }
 return s[0] != '='
}

// ValidateResourceHTTPOrigin permits plaintext only on literal loopback IPs,
// never on remote endpoints. Credentials require TLS even on loopback.
func ValidateResourceHTTPOrigin(raw, token string) error {
 u, err := url.Parse(raw)
 if err != nil || u.Hostname() == "" || u.User != nil || u.Fragment != "" || u.RawQuery != "" || (u.Scheme != "https" && u.Scheme != "http") { return ErrCacheTransport }
 if token != "" && !validResourceBearer(token) { return ErrCacheTransport }
 if u.Scheme == "http" {
  ip := net.ParseIP(u.Hostname())
  if ip == nil || !ip.IsLoopback() || token != "" { return ErrCacheTransport }
 }
 return nil
}

func resourceNoRedirectClient(client *http.Client) *http.Client {
 if client == nil { client = http.DefaultClient }
 copy := *client
 copy.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
 return &copy
}

// resourceVerifiedClient refuses explicitly insecure TLS configurations.
func resourceVerifiedClient(client *http.Client) (*http.Client,error) {
 if client == nil { client = http.DefaultClient }
 transport := client.Transport
 if transport == nil { transport = http.DefaultTransport }
 t, ok := transport.(*http.Transport)
 if !ok { return nil, ErrCacheTransport }
 if t.TLSClientConfig != nil {
  if t.TLSClientConfig.InsecureSkipVerify || (t.TLSClientConfig.MaxVersion != 0 && t.TLSClientConfig.MaxVersion < tls.VersionTLS12) { return nil,ErrCacheTransport }
 }
 return resourceNoRedirectClient(client),nil
}
