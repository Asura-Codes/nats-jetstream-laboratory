package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/nats-io/nats.go"
)

func main() {
	url := flag.String("url", nats.DefaultURL, "NATS URL")
	count := flag.Int("count", 10, "Number of log messages to emit")
	region := flag.String("region", "us-east", "Region tag")
	flag.Parse()

	nc, err := nats.Connect(*url)
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Drain()

	levels := []string{"info", "warn", "error", "debug"}

	fmt.Printf("--- Log Emitter Starting (%d messages) ---\n", *count)

	for i := 1; i <= *count; i++ {
		level := levels[rand.Intn(len(levels))]
		subject := fmt.Sprintf("logs.%s.%s", *region, level)
		payload := fmt.Sprintf("AppLog [%d] - Something happened at %v", i, time.Now().Format(time.RFC3339))

		if err := nc.Publish(subject, []byte(payload)); err != nil {
			log.Printf("Error publishing: %v", err)
		} else {
			fmt.Printf("[PUB] %s: %s\n", subject, payload)
		}

		time.Sleep(200 * time.Millisecond)
	}

	fmt.Println("Emission complete.")
}
