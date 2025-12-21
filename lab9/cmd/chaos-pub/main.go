package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/nats-io/nats.go"
)

func main() {
	// Accept multiple servers for the initial connect string, although NATS discovers them.
	url := flag.String("url", "nats://localhost:4224,nats://localhost:4223,nats://localhost:4222", "Cluster URLs")
	flag.Parse()

	opts := []nats.Option{
		nats.Name("ChaosPublisher"),
		nats.DontRandomize(), // Start with n3, which keeps running
		nats.ReconnectWait(2 * time.Second),
		nats.MaxReconnects(-1), // Infinite reconnects
		nats.DisconnectErrHandler(func(nc *nats.Conn, err error) {
			log.Printf("Disconnected: %v", err)
		}),
		nats.ReconnectHandler(func(nc *nats.Conn) {
			log.Printf("Reconnected to %s", nc.ConnectedUrl())
		}),
	}

	nc, err := nats.Connect(*url, opts...)
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Drain()

	i := 0
	for {
		i++
		payload := fmt.Sprintf("Msg-%d", i)
		err := nc.Publish("chaos.data", []byte(payload))
		if err != nil {
			log.Printf("Publish Failed: %v", err)
		} else {
			fmt.Printf("[PUB] %s -> %s\n", payload, nc.ConnectedUrl())
		}
		time.Sleep(500 * time.Millisecond)
	}
}
