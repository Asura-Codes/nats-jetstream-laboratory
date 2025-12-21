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
	url := flag.String("url", "nats://localhost:5222", "Local Cluster URL") // Default to LON
	flag.Parse()

	nc, err := nats.Connect(*url, nats.Name("GlobalSubscriber"))
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Drain()

	fmt.Printf("Connected to %s. Waiting for global orders...\n", nc.ConnectedUrl())

	// Subscribe to all orders from all regions
	// Due to Gateway logic, interest graph is propagated.
	// Since we subscribe to "orders.>" (LON cluster tells NYC cluster: "I have interest in orders.>")
	_, err = nc.Subscribe("orders.>", func(msg *nats.Msg) {
		fmt.Printf("[RCV] %s (via %s)\n", string(msg.Data), msg.Subject)
	})
	if err != nil {
		log.Fatal(err)
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
}
