package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

func main() {
	url := flag.String("url", nats.DefaultURL, "NATS URL")
	streamName := flag.String("stream", "ORDERS", "Stream Name")
	subjects := flag.String("subjects", "orders.>", "Stream Subjects")
	flag.Parse()

	nc, err := nats.Connect(*url)
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Drain()

	js, err := jetstream.New(nc)
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	fmt.Printf("Configuring Stream '%s' for subjects '%s'...\n", *streamName, *subjects)

	cfg := jetstream.StreamConfig{
		Name:       *streamName,
		Subjects:   []string{*subjects},
		Storage:    jetstream.FileStorage,
		Retention:  jetstream.LimitsPolicy,
		MaxMsgs:    10000,
		Duplicates: 5 * time.Minute, // Deduplication Window
	}

	// Idempotent Create/Update
	s, err := js.CreateOrUpdateStream(ctx, cfg)
	if err != nil {
		log.Fatalf("Error creating stream: %v", err)
	}

	info := s.CachedInfo()
	fmt.Printf("Stream Ready: %s\n", info.Config.Name)
	fmt.Printf(" - Storage: %v\n", info.Config.Storage)
	fmt.Printf(" - Subjects: %v\n", info.Config.Subjects)
	fmt.Printf(" - Dedup Window: %v\n", info.Config.Duplicates)
}
