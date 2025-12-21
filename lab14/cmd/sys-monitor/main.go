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
	flag.Parse()

	// Only users of the system account may read $SYS, see nats-server/jetstream.conf
	nc, err := nats.Connect(*url, nats.Name("SystemWatchdog"))
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Drain()

	fmt.Println("--- System Watchdog Online ---")
	fmt.Println("Monitoring $SYS.> for server events...")

	// Listen for ALL system events
	sub, err := nc.Subscribe("$SYS.>", func(msg *nats.Msg) {
		fmt.Printf("[SYS EVENT] Subject: %s\n", msg.Subject)
		fmt.Printf("            Payload: %s\n", string(msg.Data))
	})
	if err != nil {
		log.Fatal(err)
	}
	sub.SetPendingLimits(-1, -1) // Don't drop any system events

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
}
