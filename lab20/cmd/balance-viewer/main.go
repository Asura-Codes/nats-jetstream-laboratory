package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

type EventType string

const (
	Credit EventType = "CREDIT"
	Debit  EventType = "DEBIT"
)

type TransactionEvent struct {
	AccountID string    `json:"account_id"`
	Type      EventType `json:"type"`
	Amount    float64   `json:"amount"`
	Timestamp time.Time `json:"timestamp"`
}

func main() {
	nc, err := nats.Connect(nats.DefaultURL)
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Close()

	js, _ := jetstream.New(nc)
	ctx := context.Background()

	s, err := js.Stream(ctx, "LEDGER")
	if err != nil {
		log.Fatal("Ledger stream not found. Run writer first.")
	}

	fmt.Println("--- Balance Viewer (State Reconstruction) ---")
	fmt.Println("Replaying Ledger to calculate current balances...")

	// In CQRS/Event Sourcing, we read the entire history to build the "Read Model" (Current Balance)
	balances := make(map[string]float64)
	count := 0

	cons, err := s.CreateOrUpdateConsumer(ctx, jetstream.ConsumerConfig{
		Name:          "BalanceCalculator",
		DeliverPolicy: jetstream.DeliverAllPolicy, // Replay from start
		AckPolicy:     jetstream.AckNonePolicy,    // We just want to observe
	})
	if err != nil {
		log.Fatal(err)
	}
	msgs, err := cons.Messages()
	if err != nil {
		log.Fatal(err)
	}
	defer msgs.Stop()

	// Read up to the last event that is in the stream now. A real read model would keep watching.
	last := s.CachedInfo().State.LastSeq
	for seq := uint64(0); seq < last; {
		msg, err := msgs.Next()
		if err != nil {
			log.Fatal(err)
		}
		meta, err := msg.Metadata()
		if err != nil {
			log.Fatal(err)
		}
		seq = meta.Sequence.Stream

		var ev TransactionEvent
		if err := json.Unmarshal(msg.Data(), &ev); err != nil {
			log.Fatal(err)
		}
		if ev.Type == Credit {
			balances[ev.AccountID] += ev.Amount
		} else {
			balances[ev.AccountID] -= ev.Amount
		}
		count++
	}

	fmt.Printf("\nSummary: Processed %d events.\n", count)
	fmt.Println("-------------------------------")
	fmt.Printf("%-10s | %s\n", "Account", "Balance")
	fmt.Println("-------------------------------")
	for acc, bal := range balances {
		fmt.Printf("%-10s | $%.2f\n", acc, bal)
	}
}
