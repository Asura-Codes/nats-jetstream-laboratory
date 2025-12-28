package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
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

	// 1. Create Ledger Stream
	_, err = js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
		Name:     "LEDGER",
		Subjects: []string{"ledger.batch.>"},
		Storage:  jetstream.FileStorage,
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("--- Ledger Writer Started ---")
	accounts := []string{"ACC-101", "ACC-202", "ACC-303"}

	for i := 0; i < 15; i++ {
		acc := accounts[rand.Intn(len(accounts))]
		t := Credit
		if rand.Float32() > 0.6 {
			t = Debit
		}
		amount := float64(rand.Intn(500) + 10)

		event := TransactionEvent{
			AccountID: acc,
			Type:      t,
			Amount:    amount,
			Timestamp: time.Now(),
		}

		data, _ := json.Marshal(event)
		subject := fmt.Sprintf("ledger.batch.%s", acc)

		_, err := js.Publish(ctx, subject, data)
		if err != nil {
			log.Printf("Error publishing: %v", err)
			continue
		}

		fmt.Printf("[LEDGER APPEND] %s: %s %.2f\n", acc, t, amount)
		time.Sleep(200 * time.Millisecond)
	}
}
