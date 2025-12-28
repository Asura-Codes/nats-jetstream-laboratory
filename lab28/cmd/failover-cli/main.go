package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

const (
	eastURL = "nats://127.0.0.1:4222"
	westURL = "nats://127.0.0.1:4224"
	orders  = 5
)

func main() {
	mode := flag.String("mode", "", "Mode: setup, populate, failover")
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	var err error
	switch *mode {
	case "setup":
		err = setup(ctx)
	case "populate":
		err = populate(ctx)
	case "failover":
		err = failover(ctx)
	default:
		err = fmt.Errorf("usage: -mode [setup|populate|failover]")
	}
	if err != nil {
		log.Fatal(err)
	}
}

func connect(url string) (*nats.Conn, jetstream.JetStream, error) {
	nc, err := nats.Connect(url)
	if err != nil {
		return nil, nil, fmt.Errorf("connect to %s: %w", url, err)
	}
	js, err := jetstream.New(nc)
	return nc, js, err
}

// setup creates the stream in the East and a mirror of it in the West.
func setup(ctx context.Context) error {
	ncEast, east, err := connect(eastURL)
	if err != nil {
		return err
	}
	defer ncEast.Close()

	fmt.Println("[EAST] Creating stream 'ORDERS'...")
	if _, err := east.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
		Name:     "ORDERS",
		Subjects: []string{"orders.>"},
	}); err != nil {
		return fmt.Errorf("create stream in the East: %w", err)
	}

	ncWest, west, err := connect(westURL)
	if err != nil {
		return err
	}
	defer ncWest.Close()

	fmt.Println("[WEST] Creating 'ORDERS_MIRROR', a mirror of 'ORDERS' in the domain EAST...")
	if _, err := west.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
		Name:   "ORDERS_MIRROR",
		Mirror: &jetstream.StreamSource{Name: "ORDERS", Domain: "EAST"},
	}); err != nil {
		return fmt.Errorf("create mirror in the West: %w", err)
	}
	return nil
}

// populate writes to the East and waits until the West has a copy.
func populate(ctx context.Context) error {
	ncEast, east, err := connect(eastURL)
	if err != nil {
		return err
	}
	defer ncEast.Close()

	for i := 1; i <= orders; i++ {
		msg := fmt.Sprintf("Order-%d", i)
		if _, err := east.Publish(ctx, "orders.new", []byte(msg)); err != nil {
			return fmt.Errorf("publish %s: %w", msg, err)
		}
		fmt.Printf("[EAST] Stored: %s\n", msg)
	}

	ncWest, west, err := connect(westURL)
	if err != nil {
		return err
	}
	defer ncWest.Close()

	mirror, err := west.Stream(ctx, "ORDERS_MIRROR")
	if err != nil {
		return err
	}
	for {
		info, err := mirror.Info(ctx)
		if err != nil {
			return fmt.Errorf("the mirror is not complete: %w", err)
		}
		if info.State.Msgs == orders {
			fmt.Printf("[WEST] The mirror has all %d orders.\n", orders)
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// failover turns the mirror into a normal stream that accepts new orders.
func failover(ctx context.Context) error {
	nc, west, err := connect(westURL)
	if err != nil {
		return err
	}
	defer nc.Close()

	mirror, err := west.Stream(ctx, "ORDERS_MIRROR")
	if err != nil {
		return err
	}
	cfg := mirror.CachedInfo().Config
	fmt.Printf("[WEST] East is offline. The mirror still has %d orders.\n", mirror.CachedInfo().State.Msgs)

	// A mirror is read-only. Without the mirror setting it is a normal stream with its own subjects.
	cfg.Mirror = nil
	cfg.Subjects = []string{"orders.recovery.>"}
	if _, err := west.UpdateStream(ctx, cfg); err != nil {
		return fmt.Errorf("promote the mirror: %w", err)
	}
	fmt.Println("[WEST] The mirror is now a normal stream.")

	ack, err := west.Publish(ctx, "orders.recovery.new", []byte("Order-6"))
	if err != nil {
		return fmt.Errorf("publish in the West: %w", err)
	}
	fmt.Printf("[WEST] Stored: Order-6 (Seq: %d)\n", ack.Sequence)
	return nil
}
