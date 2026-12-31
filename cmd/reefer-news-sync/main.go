package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	reeferreview "github.com/420integrated/420-integrated/reefer-review"
)

func main() {
	if strings.EqualFold(strings.TrimSpace(os.Getenv("REEFER_REVIEW_EMBEDDED_POLLING")), "true") {
		log.Print("standalone RSS poller disabled; API process owns polling")
		return
	}
	db := strings.TrimSpace(os.Getenv("REEFER_REVIEW_NEWS_DB"))
	if db == "" {
		db = ".reefer-review/news.json"
	}
	sourcePath := strings.TrimSpace(os.Getenv("REEFER_REVIEW_NEWS_SOURCES"))
	if sourcePath == "" {
		sourcePath = "config/reefer-review-news-sources.json"
	}
	registry, err := reeferreview.LoadNewsSourceRegistry(sourcePath)
	if err != nil {
		log.Fatal(err)
	}
	store, err := reeferreview.OpenFileNewsStore(db)
	if err != nil {
		log.Fatal(err)
	}
	ingestor := reeferreview.NewsIngestor{
		Store:   store,
		Fetcher: reeferreview.FeedFetcher{},
	}
	mode := strings.ToLower(strings.TrimSpace(os.Getenv("REEFER_REVIEW_FEED_MODE")))
	if mode != "" && mode != "poll" && mode != "health" && mode != "once" {
		log.Fatal("invalid feed mode")
	}
	{
		statePath := strings.TrimSpace(os.Getenv("REEFER_REVIEW_FEED_CHECKPOINT"))
		if statePath == "" {
			statePath = ".reefer-review/feed-operations.json"
		}
		operations := &reeferreview.FeedOperations{
			Path: statePath, Sources: registry, SourcesPath: sourcePath, Ingestor: ingestor,
		}
		if mode == "health" {
			health, err := operations.Health(context.Background())
			if err != nil {
				log.Fatal(err)
			}
			if err := json.NewEncoder(os.Stdout).Encode(health); err != nil {
				log.Fatal(err)
			}
			return
		}
		if mode == "poll" {
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			if err := operations.Run(ctx, 30*time.Second); err != nil && !errors.Is(err, context.Canceled) {
				log.Fatal(err)
			}
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		stats, err := operations.PollDue(ctx)
		if e := json.NewEncoder(os.Stdout).Encode(stats); e != nil {
			log.Fatal(e)
		}
		if err != nil {
			log.Fatal(err)
		}
	}
}
