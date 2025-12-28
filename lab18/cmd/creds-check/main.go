package main

import (
	"github.com/nats-io/nats.go"
	"log"
)

func main() {
	nc, err := nats.Connect("nats://localhost:4222", nats.UserCredentials("user.creds"))
	if err != nil {
		log.Fatalf("Auth Failed: %v", err)
	}
	defer nc.Close()
	log.Println("Successfully authenticated via JWT!")
}
