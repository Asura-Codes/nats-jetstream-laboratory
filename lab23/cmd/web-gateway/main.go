package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/nats-io/nats.go"
)

func main() {
	// 1. Connect to NATS (TCP)
	// We connect to the standard TCP port to publish data.
	// The Browser will connect to the WebSocket port (9222) to subscribe.
	nc, err := nats.Connect(nats.DefaultURL)
	if err != nil {
		log.Fatal("Is NATS running? (docker compose up): ", err)
	}
	defer nc.Close()

	fmt.Println("--- Backend Publisher Started ---")

	// 2. Publish Time Updates
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		for t := range ticker.C {
			msg := fmt.Sprintf("Server Time: %s", t.Format(time.TimeOnly))
			err := nc.Publish("updates.time", []byte(msg))
			if err != nil {
				log.Printf("Error publishing: %v", err)
			}
		}
	}()

	// 3. Serve Static Dashboard
	http.Handle("/", http.FileServer(http.Dir("./static")))

	fmt.Println("HTTP: http://localhost:8080")
	fmt.Println("NATS: localhost:4222 (TCP) / localhost:9222 (WS)")

	log.Fatal(http.ListenAndServe(":8080", nil))
}
