package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

func main() {
	partitionID := flag.Int("partition", 0, "Partition ID to consume (0-N)")
	flag.Parse()

	nc, err := nats.Connect("nats://localhost:4221,nats://localhost:4222,nats://localhost:4223")
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Close()

	js, _ := jetstream.New(nc)
	ctx := context.Background()

	streamName := fmt.Sprintf("CLICKS_%d", *partitionID)

	// Create consumer
	cons, err := js.CreateOrUpdateConsumer(ctx, streamName, jetstream.ConsumerConfig{
		Durable:   fmt.Sprintf("Processor_%d", *partitionID),
		AckPolicy: jetstream.AckExplicitPolicy,
	})
	if err != nil {
		log.Fatalf("Stream %s not found? Run router first. Error: %v", streamName, err)
	}

	fmt.Printf("--- Shard Processor %d Started ---\n", *partitionID)
	fmt.Printf("Consuming from Stream: %s\n", streamName)

	iter, _ := cons.Messages()
	for {
		msg, err := iter.Next()
		if err != nil {
			break
		}

		fmt.Printf("[P%d] Processing: %s\n", *partitionID, string(msg.Data()))
		msg.Ack()
		time.Sleep(100 * time.Millisecond)
	}
}
