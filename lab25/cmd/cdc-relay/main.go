package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

// Simulated DB structure (Must match App)
type DB struct {
	Users  []User   `json:"users"`
	Outbox []Outbox `json:"outbox"`
}

type User struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

type Outbox struct {
	ID        string    `json:"id"`
	EventType string    `json:"type"`
	Payload   string    `json:"payload"`
	CreatedAt time.Time `json:"created_at"`
	Sent      bool      `json:"sent"`
}

func main() {
	nc, err := nats.Connect(nats.DefaultURL)
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Close()

	js, _ := jetstream.New(nc)
	ctx := context.Background()

	// Ensure target stream exists
	js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
		Name:     "EVENTS",
		Subjects: []string{"events.>"},
	})

	fmt.Println("--- CDC Relay Started ---")
	fmt.Println("Polling 'Outbox' table...")

	for {
		// 1. Poll DB for unsent events
		db := loadDB()
		dirty := false

		for i, evt := range db.Outbox {
			if !evt.Sent {
				fmt.Printf("[CDC] Found unsent event: %s\n", evt.ID)

				// 2. Publish to NATS
				// In a real CDC, we might rely on the DB's replication log,
				// but polling the outbox is a valid pattern.
				subject := fmt.Sprintf("events.%s", evt.EventType)
				ack, err := js.Publish(ctx, subject, []byte(evt.Payload))

				if err != nil {
					log.Printf("Failed to publish: %v", err)
					continue // Retry next loop
				}

				fmt.Printf("[CDC] Published to NATS: %s (Seq: %d, Duplicate: %v)\n", subject, ack.Sequence, ack.Duplicate)

				// SIMULATE CRASH: If configured, crash after Publish but BEFORE DB update.
				// This proves that upon restart, we will find this event again and re-publish it.
				// This is "At-Least-Once Delivery".
				if os.Getenv("CRASH") == "true" {
					fmt.Println("!!! CRASHING RELAY (Simulating Failure before DB Update) !!!")
					panic("Simulated Crash")
				}

				// 3. Mark as Sent (Update DB)
				db.Outbox[i].Sent = true
				dirty = true
			}
		}

		if dirty {
			saveDB(db)
			fmt.Println("[CDC] DB Updated (Marked events as sent).")
		}

		time.Sleep(2 * time.Second)
	}
}

func loadDB() DB {
	data, err := os.ReadFile("db.json")
	if os.IsNotExist(err) {
		return DB{}
	}
	var db DB
	json.Unmarshal(data, &db)
	return db
}

func saveDB(db DB) {
	data, _ := json.MarshalIndent(db, "", "  ")
	os.WriteFile("db.json", data, 0644)
}
