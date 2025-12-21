package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/nats-io/nats.go"
)

func main() {
	url := flag.String("url", "nats://localhost:4222", "Local Cluster URL") // Default to NYC
	flag.Parse()

	nc, err := nats.Connect(*url, nats.Name("RegionPublisher"))
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Drain()

	fmt.Printf("Connected to %s. Publishing global events...\n", nc.ConnectedUrl())

	for i := 1; i <= 5; i++ {
		msg := fmt.Sprintf("Event #%d from NYC", i)

		// Publish to a subject that is of interest globally
		// subject: "orders.us"
		err := nc.Publish("orders.us", []byte(msg))
		if err != nil {
			log.Printf("Error publishing: %v", err)
		} else {
			fmt.Printf("[SENT] %s\n", msg)
		}
		time.Sleep(1 * time.Second)
	}
}
