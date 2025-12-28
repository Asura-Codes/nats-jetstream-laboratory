package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/cespare/xxhash/v2"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

const NumPartitions = 3

func main() {
	nc, err := nats.Connect("nats://localhost:4221,nats://localhost:4222,nats://localhost:4223")
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Close()

	js, _ := jetstream.New(nc)
	ctx := context.Background()

	// Ensure streams exist for partitions
	// In reality, you might use one stream with subjects "clicks.>"
	// But for strict isolation, we'll create one stream per partition here to visualize it.
	for i := 0; i < NumPartitions; i++ {
		streamName := fmt.Sprintf("CLICKS_%d", i)
		subject := fmt.Sprintf("clicks.%d", i)
		targetTag := fmt.Sprintf("shard-%d", i)

		fmt.Printf("Creating Stream %s -> Placement: %s\n", streamName, targetTag)

		s, err := js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
			Name:     streamName,
			Subjects: []string{subject},
			Placement: &jetstream.Placement{
				Tags: []string{targetTag},
			},
		})
		if err != nil {
			log.Fatalf("Stream %s: %v", streamName, err)
		}
		if c := s.CachedInfo().Cluster; c != nil {
			fmt.Printf(" -> stored on %s\n", c.Leader)
		}
	}

	fmt.Println("--- Click Router Started ---")
	users := []string{"user-a", "user-b", "user-c", "user-d", "user-e"}

	for i := 0; i < 20; i++ {
		user := users[rand.Intn(len(users))]
		partition := hashUser(user) % NumPartitions

		msg := fmt.Sprintf("Click from %s (Event %d)", user, i)
		subject := fmt.Sprintf("clicks.%d", partition)

		_, err := js.Publish(ctx, subject, []byte(msg))
		if err != nil {
			log.Println(err)
		} else {
			fmt.Printf("[ROUTER] %s -> %s\n", user, subject)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func hashUser(u string) uint64 {
	return xxhash.Sum64String(u)
}
