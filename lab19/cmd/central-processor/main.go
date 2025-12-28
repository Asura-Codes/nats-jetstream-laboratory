package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/nats-io/nats.go"
)

func main() {
	nc, err := nats.Connect(nats.DefaultURL)
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Close()

	// NOTE: NATS converts MQTT topics 'sensors/temperature'
	// into NATS subjects 'sensors.temperature' by default.
	subject := "sensors.temperature"

	fmt.Printf("---" + " NATS Central Processor Started ---" + "\n")
	fmt.Printf("Listening for converted MQTT data on subject: %s\n", subject)

	nc.Subscribe(subject, func(m *nats.Msg) {
		fmt.Printf("[NATS RCV] Received Data: %s\n", string(m.Data))
	})

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
}
