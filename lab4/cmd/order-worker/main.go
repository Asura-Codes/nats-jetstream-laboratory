package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

func main() {
	url := flag.String("url", nats.DefaultURL, "NATS URL")
	name := flag.String("name", "worker-1", "Worker ID")
	flag.Parse()

	nc, err := nats.Connect(*url)
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Drain()

	js, err := jetstream.New(nc)
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	// 1. Create Durable Consumer (Pull-based)
	// WorkQueuePolicy stream + Explicit Ack = classic queue worker
	consumer, err := js.CreateOrUpdateConsumer(ctx, "WORK_QUEUE", jetstream.ConsumerConfig{
		Durable:   "PROCESSOR",
		AckPolicy: jetstream.AckExplicitPolicy,
	})
	if err != nil {
		log.Fatalf("Consumer setup failed: %v", err)
	}

	fmt.Printf("[%s] Waiting for jobs...\n", *name)

	// 2. Consume Loop
	it, err := consumer.Consume(func(msg jetstream.Msg) {
		data := string(msg.Data())
		fmt.Printf("[%s] Received: %s\n", *name, data)

		// Simulate "Poison Message" logic
		if data == "POISON" {
			fmt.Printf("[%s] !!! POISON DETECTED !!! Terminating message.\n", *name)
			// Terminate: Removes from stream, does NOT redeliver
			if err := msg.Term(); err != nil {
				log.Printf("Error terminating: %v", err)
			}
			return
		}

		// Simulate Processing
		sleepTime := time.Duration(rand.Intn(500)) * time.Millisecond
		time.Sleep(sleepTime)

		// Acknowledge
		if err := msg.Ack(); err != nil {
			log.Printf("Error acking: %v", err)
		} else {
			fmt.Printf("[%s] Completed: %s\n", *name, data)
		}
	})
	if err != nil {
		log.Fatal(err)
	}
	defer it.Stop()

	// Wait for Signal
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	fmt.Println("Shutting down...")
}
