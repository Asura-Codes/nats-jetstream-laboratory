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
	op := flag.String("op", "add", "Operation: add, sub")
	a := flag.Int("a", 0, "First number")
	b := flag.Int("b", 0, "Second number")
	flag.Parse()

	nc, err := nats.Connect(*url)
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Drain()

	subject := fmt.Sprintf("math.%s", *op)

	payload := fmt.Sprintf("%d,%d", *a, *b)

	// Request-Reply
	msg, err := nc.Request(subject, []byte(payload), 2*time.Second)
	if err != nil {
		log.Fatalf("Request failed: %v", err)
	}

	fmt.Printf("Result: %s\n", string(msg.Data))
}
