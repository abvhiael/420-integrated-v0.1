package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/420integrated/420-integrated/reefer-review/walletgateway"
)

// Run as a separately configured TLS process; the publisher backend connects
// via its own configured Identity provider transport. No new paid service is
// required for local qualification.
func runWalletGateway(ctx context.Context) error {
	f, err := os.Open(os.Getenv("REEFER_REVIEW_WALLET_GATEWAY_CONFIG"))
	if err != nil {
		return errors.New("Wallet gateway configuration required")
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, (1<<20)+1))
	if err != nil || len(raw) > 1<<20 {
		return errors.New("invalid Wallet gateway configuration")
	}
	var config walletgateway.Config
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&config) != nil || d.Decode(new(any)) != io.EOF {
		return errors.New("invalid Wallet gateway configuration")
	}
	gateway, err := walletgateway.New(config, nil)
	if err != nil {
		return err
	}
	if err := gateway.Ready(ctx); err != nil {
		return err
	}
	handler, err := gateway.Handler(os.Getenv("REEFER_REVIEW_WALLET_GATEWAY_SECRET"))
	if err != nil {
		return err
	}
	server := &http.Server{Addr: envDefault("REEFER_REVIEW_WALLET_GATEWAY_LISTEN", "127.0.0.1:8097"), Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 30 * time.Second}
	done := make(chan error, 1)
	go func() {
		done <- server.ListenAndServeTLS(os.Getenv("REEFER_REVIEW_WALLET_GATEWAY_TLS_CERT"), os.Getenv("REEFER_REVIEW_WALLET_GATEWAY_TLS_KEY"))
	}()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := server.Shutdown(shutdown)
		if err != nil {
			_ = server.Close()
		}
		return err
	}
}
