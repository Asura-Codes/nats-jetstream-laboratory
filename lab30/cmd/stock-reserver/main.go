package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

func main() {
	nc, err := nats.Connect("nats://127.0.0.1:4222")
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Close()

	js, _ := jetstream.New(nc)
	ctx := context.Background()

	// Ensure stream exists with Deduplication Window
	_, err = js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
		Name:       "INVENTORY",
		Subjects:   []string{"inventory.reserve"},
		Duplicates: 2 * time.Minute, // Deduplication window
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("--- Stock Reserver Started ---")

	// 1. Send First Reservation
	resID := "res-12345"
	fmt.Printf("[RESERVER] Sending reservation %s...\n", resID)

	ack, err := js.Publish(ctx, "inventory.reserve", []byte("Product: Laptop, Qty: 1"),
		jetstream.WithMsgID(resID))

	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf(" -> ACK: Seq %d\n", ack.Sequence)

	// 2. Simulate a network glitch and retry (Same Msg ID)
	fmt.Printf("[RESERVER] Simulating Retry for %s (Duplicate)...\n", resID)

	ack2, err := js.Publish(ctx, "inventory.reserve", []byte("Product: Laptop, Qty: 1"),
		jetstream.WithMsgID(resID))

	if err != nil {
		log.Fatal(err)
	}

	// JetStream will return the original sequence number for a duplicate!
	fmt.Printf(" -> ACK: Seq %d (IsDuplicate: %v)\n", ack2.Sequence, ack2.Duplicate)
	if ack2.Duplicate {
		fmt.Println(" -> Success: NATS caught the duplicate!")
	}
}
