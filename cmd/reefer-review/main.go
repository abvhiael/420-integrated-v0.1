package main

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if len(os.Args) == 2 && os.Args[1] == "rights-gateway" {
		exitOnError(runRRRightsGateway(ctx))
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "rights-subject" {
		exitOnError(runRRRightsSubject())
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "rights-binding" {
		exitOnError(runRRRightsBinding(ctx))
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "storage-gateway" {
		exitOnError(runRRStorageGateway(ctx))
		return
	}
	if len(os.Args) == 3 && os.Args[1] == "storage-placement" {
		exitOnError(runRRStoragePlacement(os.Args[2]))
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "wallet-gateway" {
		exitOnError(runWalletGateway(ctx))
		return
	}
	c, err := loadRuntimeConfig()
	exitOnError(err)
	// The executable independently refuses unqualified deployment modes.
	mode := c.mode
	if mode != "development" && mode != "news-only" && mode != "integrated" {
		exitOnError(errors.New("unqualified deployment mode"))
	}
	exitOnError(run(ctx, c))
}
