package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/nats-io/nats.go"
)

// hub-monitor prints what arrives at the hub, so that the gap during the outage is visible.
func main() {
	url := flag.String("url", nats.DefaultURL, "Hub URL")
	flag.Parse()

	nc, err := nats.Connect(*url,
		nats.MaxReconnects(-1),
		nats.ReconnectWait(500*time.Millisecond),
		nats.DisconnectErrHandler(func(*nats.Conn, error) { fmt.Println("[HUB] --- offline ---") }),
		nats.ReconnectHandler(func(*nats.Conn) { fmt.Println("[HUB] --- online ---") }),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Close()

	if _, err := nc.Subscribe("sensors.>", func(m *nats.Msg) {
		fmt.Printf("[HUB] %s: %s\n", m.Subject, m.Data)
	}); err != nil {
		log.Fatal(err)
	}
	select {}
}
