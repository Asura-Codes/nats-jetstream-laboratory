package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

func main() {
	nc, err := nats.Connect(nats.DefaultURL)
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Close()

	js, _ := jetstream.New(nc)
	ctx := context.Background()

	// 1. Initialize KV for State
	kv, err := js.CreateOrUpdateKeyValue(ctx, jetstream.KeyValueConfig{
		Bucket: "saga_state",
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("--- Durable Saga Orchestrator Started ---")

	// 2. Recovery Phase (Check for crashed sagas)
	recoverSagas(ctx, kv, nc)

	// 3. Start New Saga
	sagaID := fmt.Sprintf("saga-%d", time.Now().UnixMilli())
	fmt.Printf("[SAGA %s] Started.\n", sagaID)

	// Step 1: Book Flight
	fmt.Printf("[SAGA %s] Step 1: Booking Flight...\n", sagaID)
	resp, err := nc.Request("book.flight", []byte(sagaID), 2*time.Second)
	if err != nil || string(resp.Data) != "OK" {
		log.Printf("Flight Booking Failed: %v", err)
		return
	}

	// PERSIST STATE: Flight is booked. If we crash now, we must compensate.
	kv.Put(ctx, sagaID, []byte("FLIGHT_BOOKED"))
	fmt.Printf("[SAGA %s] Flight Booked. State Persisted.\n", sagaID)

	// CRASH DEMONSTRATION: Panic if CRASH env var is set
	if os.Getenv("CRASH") == "true" {
		fmt.Printf("[SAGA %s] !!! CRASHING ORCHESTRATOR !!!\n", sagaID)
		panic("Simulated System Failure")
	}

	// Step 2: Book Hotel (Will Fail)
	fmt.Printf("[SAGA %s] Step 2: Booking Hotel...\n", sagaID)
	resp, err = nc.Request("book.hotel", []byte(sagaID), 2*time.Second)

	if err != nil || string(resp.Data) != "OK" {
		fmt.Printf("[SAGA %s] Hotel Failed. rolling back...\n", sagaID)
		rollback(ctx, nc, kv, sagaID)
		return
	}

	// Success
	kv.Put(ctx, sagaID, []byte("COMPLETE"))
	fmt.Printf("[SAGA %s] Travel Booking Complete!\n", sagaID)
}

func recoverSagas(ctx context.Context, kv jetstream.KeyValue, nc *nats.Conn) {
	keys, _ := kv.Keys(ctx)
	for _, k := range keys {
		entry, _ := kv.Get(ctx, k)
		state := string(entry.Value())

		// A saga in one of these states was interrupted. If it is neither COMPLETE nor ROLLED_BACK
		// and it's "old" (short timeout for lab demo), we compensate.
		if state == "FLIGHT_BOOKED" || state == "COMPENSATING" {
			if time.Since(entry.Created()) > 2*time.Second {
				fmt.Printf("[RECOVERY] Found orphaned saga %s. Rolling back...\n", k)
				rollback(ctx, nc, kv, k)
			}
		}
	}
}

func rollback(ctx context.Context, nc *nats.Conn, kv jetstream.KeyValue, sagaID string) {
	// 1. Remember that the compensation has started
	if _, err := kv.Put(ctx, sagaID, []byte("COMPENSATING")); err != nil {
		log.Fatal(err)
	}

	// 2. Cancel the flight and wait for the confirmation
	fmt.Printf("[ROLLBACK %s] Compensating Flight...\n", sagaID)
	resp, err := nc.Request("compensate.flight", []byte(sagaID), 2*time.Second)
	if err != nil || string(resp.Data) != "OK" {
		// The state stays COMPENSATING, so the next start tries again.
		fmt.Printf("[ROLLBACK %s] Not confirmed: %v\n", sagaID, err)
		return
	}

	// 3. Only now the saga is finished
	if _, err := kv.Put(ctx, sagaID, []byte("ROLLED_BACK")); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("[ROLLBACK %s] Done.\n", sagaID)
}
