package main

import (
	"flag"
	"fmt"
	"log"
	"net/url"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
)

func main() {
	hubUrl := flag.String("hub", "nats://localhost:4222", "Hub URL")
	flag.Parse()

	// 1. Configure Embedded Leafnode
	opts := &server.Options{
		ServerName: "sensor-edge-01",
		Host:       "127.0.0.1",
		Port:       -1, // Random ephemeral port
		LeafNode: server.LeafNodeOpts{
			Remotes: []*server.RemoteLeafOpts{
				{
					URLs: []*url.URL{parseUrl(*hubUrl)},
				},
			},
		},
	}

	// 2. Start Server
	ns, err := server.NewServer(opts)
	if err != nil {
		log.Fatal(err)
	}

	go ns.Start()

	if !ns.ReadyForConnections(10 * time.Second) {
		log.Fatal("Embedded server not ready")
	}

	// 3. Connect Local Client
	clientUrl := ns.ClientURL()
	fmt.Printf("Edge Node Started at %s\n", clientUrl)

	nc, err := nats.Connect(clientUrl)
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Drain()

	// 4. Publish Loop
	i := 0
	for {
		i++
		msg := fmt.Sprintf("Reading %d", i)
		err := nc.Publish("sensors.temp", []byte(msg))
		if err != nil {
			log.Printf("Local Publish Fail: %v", err)
		} else {
			fmt.Printf("[EDGE] Published: %s\n", msg)
		}
		time.Sleep(1 * time.Second)
	}
}

func parseUrl(u string) *url.URL {
	ul, err := url.Parse(u)
	if err != nil {
		log.Fatal(err)
	}
	return ul
}
