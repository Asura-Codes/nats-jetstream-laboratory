package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/nats-io/nats.go"
)

func main() {
	url := flag.String("url", "tls://localhost:4443", "NATS URL")
	caFile := flag.String("ca", "certs/ca-cert.pem", "Root CA File")
	user := flag.String("user", "User1", "Username for chat")
	flag.Parse()

	// Configure TLS
	opts := []nats.Option{
		nats.Name("SecureChat"),
		nats.RootCAs(*caFile),
	}

	if *caFile != "" {
		// Verify file exists
		if _, err := os.Stat(*caFile); err != nil {
			log.Fatalf("CA File not found: %s", *caFile)
		}
		fmt.Printf("Trusting CA: %s\n", *caFile)
	}

	nc, err := nats.Connect(*url, opts...)
	if err != nil {
		log.Fatalf("Connection failed: %v", err)
	}
	defer nc.Drain()

	fmt.Printf("Secure Connection Established to %s\n", nc.ConnectedUrl())
	fmt.Println("Type a message and press ENTER (or Ctrl+C to quit):")

	// Subscribe
	nc.Subscribe("chat.secure", func(msg *nats.Msg) {
		fmt.Printf("[%s] %s\n", time.Now().Format("15:04:05"), string(msg.Data))
	})

	// Publish every line of the input
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		text := scanner.Text()
		msg := fmt.Sprintf("%s: %s", *user, text)
		err := nc.Publish("chat.secure", []byte(msg))
		if err != nil {
			log.Printf("Publish error: %v", err)
		} else {
			fmt.Printf("[SENT] %s\n", msg)
		}
	}

	// The input is closed, but messages can still arrive. Stop with Ctrl+C.
	select {}
}
