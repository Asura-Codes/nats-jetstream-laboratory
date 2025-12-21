package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/micro"
)

func main() {
	url := flag.String("url", nats.DefaultURL, "NATS URL")
	flag.Parse()

	// The user admin may use every subject, see nats-server/auth.conf
	opt := nats.UserInfo("admin", "admin_pass")
	nc, err := nats.Connect(*url, opt)
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Drain()

	handler := func(req micro.Request) {
		req.Respond([]byte("Approved"))
		fmt.Printf("[VAULT] Processed withdrawal request for %s\n", string(req.Data()))
	}

	srv, _ := micro.AddService(nc, micro.Config{
		Name:    "BankVault",
		Version: "1.0.0",
	})

	// Vault listens on 'bank.withdraw'
	// The ATM client needs permission to PUBLISH to 'bank.withdraw'
	srv.AddEndpoint("withdraw", micro.HandlerFunc(handler), micro.WithEndpointSubject("bank.withdraw"))

	fmt.Println("--- Bank Vault (Secure) Online ---")

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
}
