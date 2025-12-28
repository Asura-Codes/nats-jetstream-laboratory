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

	fmt.Println("--- Hotel Service Online ---")

	nc.Subscribe("book.hotel", func(m *nats.Msg) {
		fmt.Printf("[HOTEL] Booking request for: %s\n", string(m.Data))

		// Simulate Failure
		fmt.Println("[HOTEL] No rooms available! Rejecting.")
		m.Respond([]byte("NO_ROOMS"))
	})

	nc.Subscribe("compensate.hotel", func(m *nats.Msg) {
		fmt.Printf("[HOTEL] COMPENSATION: Cancelling booking for %s\n", string(m.Data))
		m.Respond([]byte("OK"))
	})

	select {}
}
