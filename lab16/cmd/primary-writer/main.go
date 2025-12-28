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
	url := flag.String("url", nats.DefaultURL, "NATS URL")
	flag.Parse()

	nc, err := nats.Connect(*url)
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Drain()

	js, _ := jetstream.New(nc)
	ctx := context.Background()

	// 1. Create Primary Stream
	s, err := js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
		Name:     "ORDERS_PRIMARY",
		Subjects: []string{"orders.>"},
		Storage:  jetstream.FileStorage,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Primary Stream '%s' created.\n", s.CachedInfo().Config.Name)

	// 2. Publish Data
	fmt.Println("Publishing orders...")
	for i := 1; i <= 10; i++ {
		msg := fmt.Sprintf("Order-%d", i)
		js.Publish(ctx, "orders.new", []byte(msg))
		fmt.Printf("[PUB] %s\n", msg)
		time.Sleep(500 * time.Millisecond)
	}
}
