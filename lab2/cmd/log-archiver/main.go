package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/nats-io/nats.go"
)

func main() {
	url := flag.String("url", nats.DefaultURL, "NATS URL")
	subject := flag.String("sub", "logs.>", "Subject to subscribe to")
	flag.Parse()

	nc, err := nats.Connect(*url)
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Drain()

	// Async Subscriber
	sub, err := nc.Subscribe(*subject, func(msg *nats.Msg) {
		fmt.Printf("[RCV] [%s] %s\n", msg.Subject, string(msg.Data))
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("--- Log Archiver Listening on '%s' ---\n", *subject)
	fmt.Println("Press Ctrl+C to exit")

	// Wait for Signal
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	fmt.Println("\nShutting down...")
	if err := sub.Unsubscribe(); err != nil {
		log.Printf("Error unsubscribing: %v", err)
	}
}
