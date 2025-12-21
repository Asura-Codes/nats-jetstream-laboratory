package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/nats-io/nats.go"
)

func main() {
	url := flag.String("url", nats.DefaultURL, "NATS URL")
	user := flag.String("user", "guest", "Username") // guest or teller
	pass := flag.String("pass", "guest_pass", "Password")
	amount := flag.Int("amount", 100, "Amount")
	flag.Parse()

	// Connect with limited credentials
	nc, err := nats.Connect(*url, nats.UserInfo(*user, *pass))
	if err != nil {
		log.Fatalf("Connection failed (Auth Error?): %v", err)
	}
	defer nc.Drain()

	fmt.Printf("Connected as %s. Attempting withdrawal...\n", *user)

	// Attempt to Request 'bank.withdraw'
	// If user is 'guest', this should FAIL (Permission Violation)
	// If user is 'teller', this should SUCCEED
	resp, err := nc.Request("bank.withdraw", []byte(fmt.Sprintf("%d", *amount)), 2*time.Second)
	if err != nil {
		log.Fatalf("Transaction Failed: %v", err)
	}

	fmt.Printf("Transaction Result: %s\n", string(resp.Data))
}
