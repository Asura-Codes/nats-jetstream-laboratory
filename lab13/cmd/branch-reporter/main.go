package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/nats-io/nats.go"
)

func main() {
	url := flag.String("url", "nats://localhost:4223", "Branch (Leaf) NATS URL")
	branchID := flag.String("id", "branch-01", "Branch ID")
	flag.Parse()

	nc, err := nats.Connect(*url)
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Drain()

	subject := fmt.Sprintf("sales.%s", *branchID)
	fmt.Printf("Connected to Branch Node. Reporting sales to %s...\n", subject)

	for i := 1; i <= 5; i++ {
		amount := 100 + i*10
		msg := fmt.Sprintf("Sale %d: $%d", i, amount)
		err := nc.Publish(subject, []byte(msg))
		if err != nil {
			log.Printf("Error publishing: %v", err)
		} else {
			fmt.Printf("[SENT] %s\n", msg)
		}
		time.Sleep(1 * time.Second)
	}
}
