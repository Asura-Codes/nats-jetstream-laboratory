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
	// 1. Define Flags
	url := flag.String("url", nats.DefaultURL, "NATS Server URL")
	timeout := flag.Duration("timeout", 2*time.Second, "Connection timeout")
	flag.Parse()

	// 2. Configure Options
	opts := []nats.Option{
		nats.Name("Connectivity-Check-Tool"),
		nats.Timeout(*timeout),
		nats.DisconnectErrHandler(func(nc *nats.Conn, err error) {
			log.Printf("Disconnected: %v", err)
		}),
		nats.ReconnectHandler(func(nc *nats.Conn) {
			log.Printf("Reconnected to %s", nc.ConnectedUrl())
		}),
	}

	// 3. Connect
	fmt.Printf("Connecting to %s ...\n", *url)
	start := time.Now()
	nc, err := nats.Connect(*url, opts...)
	if err != nil {
		log.Fatalf("Critical: Could not connect to NATS: %v", err)
	}
	defer nc.Drain()

	connectTime := time.Since(start)

	// 4. Gather Info
	fmt.Println("\n--- Connection Successful ---")
	fmt.Printf("Connected URL: %s\n", nc.ConnectedUrl())
	fmt.Printf("Server ID:     %s\n", nc.ConnectedServerId())
	fmt.Printf("Server Ver:    %s\n", nc.ConnectedServerVersion())
	fmt.Printf("Client IP:     %s\n", nc.ConnectedAddr())
	fmt.Printf("Connect Time:  %v\n", connectTime)

	// 5. Test RTT
	rtt, err := nc.RTT()
	if err != nil {
		log.Printf("Warning: Could not measure RTT: %v", err)
	} else {
		fmt.Printf("Round Trip:    %v\n", rtt)
	}

	// 6. Check JetStream
	js, err := jetstream.New(nc)
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	if info, err := js.AccountInfo(ctx); err != nil {
		fmt.Printf("JetStream:     Not available: %v\n", err)
	} else {
		fmt.Printf("JetStream:     Active (Memory: %d/%d bytes)\n", info.Memory, info.Limits.MaxMemory)
	}

	fmt.Println("-----------------------------")
}
