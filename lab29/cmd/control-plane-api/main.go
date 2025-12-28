package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

type TenantRequest struct {
	Name string `json:"name"`
}

type TenantResponse struct {
	AccountID string `json:"account_id"`
	Stream    string `json:"stream_name"`
	Endpoint  string `json:"endpoint"`
}

func main() {
	// Connect as the user of the account GLOBAL
	nc, err := nats.Connect("nats://admin:secret@127.0.0.1:4222")
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Close()

	js, _ := jetstream.New(nc)

	http.HandleFunc("/provision", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req TenantRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		// 1. Dynamic Provisioning Logic
		// In a real system, we'd create a NATS Account here.
		// For the lab, we'll create a dedicated Stream for this "tenant"
		// with a subject pattern that isolates them.
		streamName := "TENANT_" + req.Name
		subject := "tenants." + req.Name + ".>"

		fmt.Printf("[API] Provisioning resources for tenant: %s\n", req.Name)

		s, err := js.CreateOrUpdateStream(r.Context(), jetstream.StreamConfig{
			Name:      streamName,
			Subjects:  []string{subject},
			MaxMsgs:   100, // Quota enforcement
			Retention: jetstream.LimitsPolicy,
		})

		if err != nil {
			log.Printf("Provisioning error: %v", err)
			http.Error(w, "Provisioning failed: "+err.Error(), http.StatusInternalServerError)
			return
		}

		info, _ := s.Info(r.Context())
		fmt.Printf("[API] Stream Created: %s (Subjects: %v)\n", info.Config.Name, info.Config.Subjects)

		// Wait for leader
		time.Sleep(1 * time.Second)

		resp := TenantResponse{
			AccountID: "default", // Simplified for lab
			Stream:    streamName,
			Endpoint:  "tenants." + req.Name + ".data",
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
		fmt.Printf("[API] Successfully provisioned %s\n", streamName)
	})

	fmt.Println("Control Plane API running on :8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
