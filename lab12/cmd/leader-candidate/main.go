package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

func main() {
	url := flag.String("url", nats.DefaultURL, "NATS URL")
	id := flag.String("id", "node-1", "Candidate ID")
	flag.Parse()

	nc, err := nats.Connect(*url)
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Drain()

	js, _ := jetstream.New(nc)
	ctx := context.Background()

	// 1. Create Bucket with TTL (Lease)
	kv, err := js.CreateOrUpdateKeyValue(ctx, jetstream.KeyValueConfig{
		Bucket:      "ELECTION",
		Description: "Leader Election",
		TTL:         5 * time.Second, // Leadership expires if not renewed
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("[%s] Starting Campaign...\n", *id)

	// Campaign Loop
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	isLeader := false
	var lastRev uint64

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	for {
		select {
		case <-sig:
			if isLeader {
				// Delete the key only if it is still ours. The next candidate does not have to wait for the TTL.
				fmt.Printf("[%s] Releasing leadership\n", *id)
				if err := kv.Delete(ctx, "leader", jetstream.LastRevision(lastRev)); err != nil {
					fmt.Printf("[%s] Release failed: %v\n", *id, err)
				}
			}
			return

		case <-ticker.C:
			if isLeader {
				// Renew the lease. This fails if somebody else changed the key.
				rev, err := kv.Update(ctx, "leader", []byte(*id), lastRev)
				if err != nil {
					fmt.Printf("[%s] Lost leadership (%v)\n", *id, err)
					isLeader = false
					continue
				}
				lastRev = rev
				fmt.Printf("[%s] Renewed Lease (Rev: %d)\n", *id, rev)
				continue
			}

			// Create succeeds only if the key does not exist.
			if rev, err := kv.Create(ctx, "leader", []byte(*id)); err == nil {
				isLeader, lastRev = true, rev
				fmt.Printf("[%s] I AM THE LEADER (Rev: %d)\n", *id, rev)
			} else if e, err := kv.Get(ctx, "leader"); err == nil {
				fmt.Printf("[%s] Follower. Leader is: %s\n", *id, e.Value())
			}
		}
	}
}
