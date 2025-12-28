package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

type ProvisionResponse struct {
	AccountID string `json:"account_id"`
	Stream    string `json:"stream_name"`
	Endpoint  string `json:"endpoint"`
}

func main() {

	tenantName := "AcmeCorp"
	fmt.Printf("[TENANT %s] Signing up via Control Plane...\n", tenantName)

	reqBody, _ := json.Marshal(map[string]string{"name": tenantName})
	resp, err := http.Post("http://localhost:8080/provision", "application/json", bytes.NewBuffer(reqBody))
	if err != nil {
		log.Fatal("API is down: ", err)
	}
	defer resp.Body.Close()

	var prov ProvisionResponse
	json.NewDecoder(resp.Body).Decode(&prov)
	fmt.Printf("[TENANT %s] Received endpoint: %s\n", tenantName, prov.Endpoint)

	nc, err := nats.Connect("nats://admin:secret@127.0.0.1:4222")
	if err != nil {
		log.Fatalf("Tenant: Connect failed: %v", err)
	}
	defer nc.Close()
	js, _ := jetstream.New(nc)

	fmt.Printf("[TENANT %s] Publishing data to %s...\n", tenantName, prov.Endpoint)
	for i := 1; i <= 3; i++ {
		payload := fmt.Sprintf("Data-%d", i)
		_, err := js.Publish(context.Background(), prov.Endpoint, []byte(payload))
		if err != nil {
			log.Printf("Publish failed: %v", err)
		} else {
			fmt.Printf(" -> Published: %s\n", payload)
		}
	}

	fmt.Printf("[TENANT %s] Attempting to write to 'OtherCorp'...\n", tenantName)
	// Nothing forbids this subject. The publish fails only because no stream stores it.
	// Real tenants need their own account or user permissions, see labs 8 and 21.
	_, err = js.Publish(context.Background(), "tenants.OtherCorp.data", []byte("Evil Data"))
	if err != nil {
		fmt.Printf(" -> Not stored: %v\n", err)
	} else {
		fmt.Println(" -> Stored in the stream of another tenant!")
	}
}
