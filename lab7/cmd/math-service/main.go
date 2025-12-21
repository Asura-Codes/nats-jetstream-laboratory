package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/micro"
)

func main() {
	url := flag.String("url", nats.DefaultURL, "NATS URL")
	flag.Parse()

	nc, err := nats.Connect(*url)
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Drain()

	// Define handlers
	handleAdd := func(req micro.Request) {
		// Simplification: Parsing raw bytes as "A,B"

		payload := string(req.Data())
		var a, b int
		fmt.Sscanf(payload, "%d,%d", &a, &b)

		result := a + b
		req.Respond([]byte(strconv.Itoa(result)))
		fmt.Printf("[ADD] %d + %d = %d\n", a, b, result)
	}

	handleSub := func(req micro.Request) {
		payload := string(req.Data())
		var a, b int
		fmt.Sscanf(payload, "%d,%d", &a, &b)

		result := a - b
		req.Respond([]byte(strconv.Itoa(result)))
		fmt.Printf("[SUB] %d - %d = %d\n", a, b, result)
	}

	// Create Service
	srv, err := micro.AddService(nc, micro.Config{
		Name:        "MathService",
		Version:     "1.0.0",
		Description: "Simple Math Operations",
	})
	if err != nil {
		log.Fatal(err)
	}

	// Add Endpoints
	// The group adds the prefix: math.add and math.sub
	g := srv.AddGroup("math")

	err = g.AddEndpoint("add", micro.HandlerFunc(handleAdd))
	if err != nil {
		log.Fatal(err)
	}

	err = g.AddEndpoint("sub", micro.HandlerFunc(handleSub))
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Service '%s' (ID: %s) started.\n", srv.Info().Name, srv.Info().ID)

	// Wait
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
}
