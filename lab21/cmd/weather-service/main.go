package main

import (
	"fmt"
	"log"

	"github.com/nats-io/nats.go"
)

func main() {
	// Connect using Provider Credentials
	nc, err := nats.Connect(nats.DefaultURL, nats.UserCredentials("provider.creds"))
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Close()

	fmt.Println("Weather Service (PROVIDER) is online...")

	// Listen for requests
	_, err = nc.Subscribe("weather.get", func(m *nats.Msg) {
		fmt.Printf("[SERVICE] Received request for city: %s\n", string(m.Data))
		resp := fmt.Sprintf("Weather in %s: 22C, Sunny", string(m.Data))
		m.Respond([]byte(resp))
	})
	if err != nil {
		log.Fatal(err)
	}

	select {}
}
