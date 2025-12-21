package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nats-io/nats.go"
)

func main() {
	url := flag.String("url", "nats://localhost:4222,nats://localhost:4223,nats://localhost:4224", "Cluster URLs")
	flag.Parse()

	opts := []nats.Option{
		nats.Name("ChaosSubscriber"),
		nats.DontRandomize(), // Start with n1, the node that run.ps1 stops
		nats.ReconnectWait(2 * time.Second),
		nats.MaxReconnects(-1),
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

	_, err = nc.Subscribe("chaos.data", func(msg *nats.Msg) {
		fmt.Printf("[RCV] %s (from %s)\n", string(msg.Data), nc.ConnectedUrl())
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Listening for chaos...")
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
}
