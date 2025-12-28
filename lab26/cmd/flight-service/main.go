package main

import (
	"fmt"
	"log"

	"github.com/nats-io/nats.go"
)

func main() {
	nc, err := nats.Connect(nats.DefaultURL)
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Close()

	fmt.Println("--- Flight Service Online ---")

	nc.Subscribe("book.flight", func(m *nats.Msg) {
		fmt.Printf("[FLIGHT] Booking request for: %s\n", string(m.Data))
		// Simulate Success
		m.Respond([]byte("OK"))
	})

	nc.Subscribe("compensate.flight", func(m *nats.Msg) {
		fmt.Printf("[FLIGHT] COMPENSATION: Cancelling booking for %s\n", string(m.Data))
		m.Respond([]byte("OK"))
	})

	select {}
}
