package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

func main() {
	url := flag.String("url", nats.DefaultURL, "NATS URL")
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
	ctx := context.Background()

	kv, err := js.CreateOrUpdateKeyValue(ctx, jetstream.KeyValueConfig{
		Bucket: "CONFIG",
	})
	if err != nil {
		log.Fatalf("KV setup failed: %v", err)
	}

	// Watch for changes
	watcher, err := kv.Watch(ctx, "app.>")
	if err != nil {
		log.Fatal(err)
	}
	defer watcher.Stop()

	fmt.Println("--- App Node Online (Watching Config) ---")

	// Handle updates in a goroutine
	go func() {
		for entry := range watcher.Updates() {
			if entry == nil {
				continue
			}

			val := string(entry.Value())
			if entry.Operation() != jetstream.KeyValuePut {
				val = "[deleted]"
			}

			fmt.Printf("[CONFIG UPDATE] Key: %s | Val: %s | Rev: %d\n", entry.Key(), val, entry.Revision())
		}
	}()

	// Keep alive
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
}
