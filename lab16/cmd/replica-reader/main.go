package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

func main() {
	url := flag.String("url", nats.DefaultURL, "NATS URL")
	flag.Parse()

	nc, err := nats.Connect(*url)
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Drain()

	js, _ := jetstream.New(nc)
	ctx := context.Background()

	// 1. Wait for the original. The server also accepts a mirror of a missing stream,
	// but then it can take a long time until the first message is copied.
	fmt.Println("Waiting for Primary Stream (ORDERS_PRIMARY)...")
	for {
		_, err := js.Stream(ctx, "ORDERS_PRIMARY")
		if err == nil {
			break
		}
		if !errors.Is(err, jetstream.ErrStreamNotFound) {
			log.Fatal(err)
		}
		time.Sleep(200 * time.Millisecond)
	}

	s, err := js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
		Name:    "ORDERS_MIRROR",
		Mirror:  &jetstream.StreamSource{Name: "ORDERS_PRIMARY"},
		Storage: jetstream.MemoryStorage,
		MaxAge:  1 * time.Hour,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Mirror Stream '%s' created (Sourcing from ORDERS_PRIMARY).\n", s.CachedInfo().Config.Name)

	// 2. Consume from the MIRROR
	// Clients consume from the mirror exactly like a normal stream.
	cons, err := s.CreateOrUpdateConsumer(ctx, jetstream.ConsumerConfig{
		Durable: "MirrorReader",
	})
	if err != nil {
		log.Fatal(err)
	}

	iter, err := cons.Messages()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Reading from Mirror...")

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		for {
			msg, err := iter.Next()
			if err != nil {
				return
			}
			fmt.Printf("[MIRROR READ] %s\n", string(msg.Data()))
			msg.Ack()
		}
	}()

	<-sig
}
