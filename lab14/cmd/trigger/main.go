package main

import (
	"log"

	"github.com/nats-io/nats.go"
)

func main() {
	// Connect to the server (using admin creds if auth is on)
	nc, err := nats.Connect("nats://admin:password@localhost:4222")
	if err != nil {
		log.Fatalf("Trigger failed to connect: %v", err)
	}
	defer nc.Close()

	log.Println("Triggering 'test.event'...")
	if err := nc.Publish("test.event", []byte("Ping")); err != nil {
		log.Fatalf("Publish failed: %v", err)
	}

	// Create a temporary subscription to force a subscription event
	sub, _ := nc.SubscribeSync("temp.sub")
	sub.Unsubscribe()
}
