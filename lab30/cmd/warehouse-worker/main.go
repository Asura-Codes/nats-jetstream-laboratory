package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

func main() {
	nc, err := nats.Connect("nats://127.0.0.1:4222")
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Close()

	js, _ := jetstream.New(nc)
	ctx := context.Background()

	// Get Consumer
	cons, err := js.CreateOrUpdateConsumer(ctx, "INVENTORY", jetstream.ConsumerConfig{
		Durable: "WAREHOUSE_WORKER",
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("--- Warehouse Worker Online ---")

	// Ask for more messages than expected. A stored duplicate would show up here.
	msgs, err := cons.Fetch(10, jetstream.FetchMaxWait(2*time.Second))
	if err != nil {
		log.Fatal(err)
	}
	count := 0
	for msg := range msgs.Messages() {
		fmt.Printf("[WORKER] Received Reservation: %s\n", msg.Data())
		if err := msg.Ack(); err != nil {
			log.Fatal(err)
		}
		count++
	}
	if err := msgs.Error(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Reservations in the stream: %d\n", count)
}
