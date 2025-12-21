package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

func main() {
	url := flag.String("url", "nats://localhost:4222", "Hub NATS URL")
	flag.Parse()

	nc, err := nats.Connect(*url)
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Drain()

	js, _ := jetstream.New(nc)
	ctx := context.Background()

	// The stream stores the sales of all branches at the hub
	streamName := "HQ_SALES"
	_, err = js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
		Name:     streamName,
		Subjects: []string{"sales.>"},
	})
	if err != nil {
		log.Fatal(err)
	}

	cons, err := js.CreateOrUpdateConsumer(ctx, streamName, jetstream.ConsumerConfig{
		Durable: "HQ_CONSUMER",
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Connected to HQ Hub. Aggregating sales from all branches...\n")

	iter, err := cons.Messages()
	if err != nil {
		log.Fatal(err)
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		for {
			msg, err := iter.Next()
			if err != nil {
				return
			}
			fmt.Printf("[HQ RCV] %s | %s\n", msg.Subject(), string(msg.Data()))
			msg.Ack()
		}
	}()

	<-sig
}
