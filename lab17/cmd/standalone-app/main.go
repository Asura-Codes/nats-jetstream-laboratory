package main

import (
	"fmt"
	"log"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
)

func main() {
	// 1. Configure Embedded Server
	opts := &server.Options{
		ServerName: "embedded-nats",
		Host:       "127.0.0.1",
		Port:       -1,   // Random Port
		NoSigs:     true, // Handle signals manually
	}

	// 2. Start Server
	ns, err := server.NewServer(opts)
	if err != nil {
		log.Fatal(err)
	}

	// Start in a goroutine
	go ns.Start()

	// Wait for readiness
	if !ns.ReadyForConnections(10 * time.Second) {
		log.Fatal("Server failed to start")
	}

	clientUrl := ns.ClientURL()
	fmt.Printf("--- Embedded NATS Server Started at %s ---\n", clientUrl)

	// 3. Connect Client (In-Process)
	nc, err := nats.Connect(clientUrl)
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Drain()

	// 4. Application Logic
	// Subscribe
	sub, err := nc.Subscribe("app.>", func(msg *nats.Msg) {
		fmt.Printf("[APP] Received: %s\n", string(msg.Data))
	})
	if err != nil {
		log.Fatal(err)
	}

	// Publish
	fmt.Println("Sending internal messages...")
	for i := 1; i <= 5; i++ {
		msg := fmt.Sprintf("Internal Event %d", i)
		nc.Publish("app.log", []byte(msg))
		time.Sleep(200 * time.Millisecond)
	}

	// Wait for processing
	sub.Unsubscribe()
	time.Sleep(500 * time.Millisecond)

	fmt.Println("--- Shutting Down ---")
	ns.Shutdown()
	ns.WaitForShutdown()
}
