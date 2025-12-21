package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

func main() {
	url := flag.String("url", nats.DefaultURL, "NATS URL")
	op := flag.String("op", "put", "Operation: put, delete")
	key := flag.String("key", "app.theme", "Config Key")
	val := flag.String("val", "dark", "Config Value")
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

	// Create/Get Bucket
	kv, err := js.CreateOrUpdateKeyValue(ctx, jetstream.KeyValueConfig{
		Bucket: "CONFIG",
	})
	if err != nil {
		log.Fatalf("KV setup failed: %v", err)
	}

	switch *op {
	case "put":
		rev, err := kv.Put(ctx, *key, []byte(*val))
		if err != nil {
			log.Fatalf("Put failed: %v", err)
		}
		fmt.Printf("Updated %s = %s (Rev: %d)\n", *key, *val, rev)

	case "delete":
		if err := kv.Delete(ctx, *key); err != nil {
			log.Fatalf("Delete failed: %v", err)
		}
		fmt.Printf("Deleted %s\n", *key)

	default:
		log.Fatalf("Unknown op: %s", *op)
	}
}
