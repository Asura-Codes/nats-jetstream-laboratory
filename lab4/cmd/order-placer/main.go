package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

func main() {
	url := flag.String("url", nats.DefaultURL, "NATS URL")
	count := flag.Int("count", 10, "Orders to generate")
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

	// Ensure Stream Exists (WorkQueue Policy)
	cfg := jetstream.StreamConfig{
		Name:      "WORK_QUEUE",
		Subjects:  []string{"orders.new"},
		Retention: jetstream.WorkQueuePolicy, // Critical: Messages disappear after Ack
	}
	_, err = js.CreateOrUpdateStream(ctx, cfg)
	if err != nil {
		log.Fatalf("Stream setup failed: %v", err)
	}

	fmt.Printf("--- Generating %d Orders ---\n", *count)
	for i := 1; i <= *count; i++ {
		payload := fmt.Sprintf("Order-%d", i)

		// Simulate a "Poison Message"
		if i == 5 {
			payload = "POISON"
		}

		if _, err := js.Publish(ctx, "orders.new", []byte(payload)); err != nil {
			log.Printf("Error: %v", err)
		} else {
			fmt.Printf("[PUB] %s\n", payload)
		}
	}
	fmt.Println("Done.")
}
