package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

func main() {
	url := flag.String("url", nats.DefaultURL, "NATS URL")
	file := flag.String("file", "data.csv", "Path to CSV file")
	flag.Parse()

	// 1. Connect
	nc, err := nats.Connect(*url)
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Drain()

	js, err := jetstream.New(nc)
	if err != nil {
		log.Fatal(err)
	}

	// 2. Open File
	f, err := os.Open(*file)
	if err != nil {
		log.Fatalf("Could not open file: %v", err)
	}
	defer f.Close()

	// 3. Process Lines
	scanner := bufio.NewScanner(f)
	ctx := context.Background()

	count := 0
	dupes := 0
	start := time.Now()

	fmt.Println("--- Starting Ingest ---")

	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Split(line, ",")
		if len(parts) < 2 {
			continue
		}

		orderID := parts[0]
		region := parts[1]
		// subject: orders.{region}
		subject := fmt.Sprintf("orders.%s", region)

		// Set Nats-Msg-Id for deduplication
		msg := &nats.Msg{
			Subject: subject,
			Data:    []byte(line),
			Header:  nats.Header{},
		}
		msg.Header.Set("Nats-Msg-Id", orderID)

		// Wait for the confirmation of every message
		ack, err := js.PublishMsg(ctx, msg)
		if err != nil {
			log.Printf("Error publishing order %s: %v", orderID, err)
			continue
		}

		if ack.Duplicate {
			dupes++
			fmt.Printf("[SKIP] Duplicate Order: %s\n", orderID)
		} else {
			count++
			fmt.Printf("[OK]   Published Order: %s (Seq: %d)\n", orderID, ack.Sequence)
		}
	}

	fmt.Printf("\n--- Ingest Complete ---\n")
	fmt.Printf("Total New:    %d\n", count)
	fmt.Printf("Duplicates:   %d\n", dupes)
	fmt.Printf("Time Taken:   %v\n", time.Since(start))
}
