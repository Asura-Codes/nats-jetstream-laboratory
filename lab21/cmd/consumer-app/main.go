package main

import (
	"fmt"
	"log"
	"time"

	"github.com/nats-io/nats.go"
)

func main() {
	// Connect using Consumer Credentials
	nc, err := nats.Connect(nats.DefaultURL, nats.UserCredentials("consumer.creds"))
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Close()

	fmt.Println("Consumer App (CONSUMER) sending request...")

	// Request from an isolated account
	msg, err := nc.Request("weather.get", []byte("London"), 2*time.Second)
	if err != nil {
		log.Fatalf("Request failed: %v", err)
	}

	fmt.Printf("[CLIENT] Service Response: %s\n", string(msg.Data))
}
