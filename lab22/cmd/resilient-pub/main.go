package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

func main() {
	urls := "nats://localhost:4221,nats://localhost:4222,nats://localhost:4223"
	nc, err := nats.Connect(urls,
		nats.MaxReconnects(-1),
		nats.ReconnectWait(1*time.Second),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Close()

	js, _ := jetstream.New(nc)
	ctx := context.Background()

	fmt.Println("Waiting for HA Cluster (R=3)...")
	var s jetstream.Stream
	for {
		s, err = js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
			Name:     "HA_DATA",
			Subjects: []string{"ha.>"},
			Replicas: 3,
			Storage:  jetstream.FileStorage,
		})
		if err == nil {
			break
		}
		fmt.Printf("Retrying... (%v)\n", err)
		time.Sleep(2 * time.Second)
	}
	fmt.Printf("HA Stream '%s' Ready.\n", s.CachedInfo().Config.Name)

	for i := 1; ; i++ {
		msg := fmt.Sprintf("Msg %d", i)
		ack, err := js.Publish(ctx, "ha.test", []byte(msg))
		if err != nil {
			fmt.Printf("[ERROR] %v\n", err)
		} else {
			fmt.Printf("[PUB] %s (Seq: %d, Node: %s)\n", msg, ack.Sequence, nc.ConnectedUrl())
		}
		time.Sleep(1 * time.Second)
	}
}
