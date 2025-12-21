package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

func main() {
	url := flag.String("url", nats.DefaultURL, "NATS URL")
	name := flag.String("name", "", "Object name to download")
	out := flag.String("out", "", "Output file path")
	flag.Parse()

	if *name == "" || *out == "" {
		log.Fatal("Please provide -name and -out")
	}

	nc, err := nats.Connect(*url)
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Drain()

	js, err := jetstream.New(nc)
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	obs, err := js.ObjectStore(ctx, "ASSETS")
	if err != nil {
		log.Fatalf("Bucket not found: %v", err)
	}

	fmt.Printf("Downloading '%s' to '%s'...\n", *name, *out)

	// Get Object
	result, err := obs.Get(ctx, *name)
	if err != nil {
		log.Fatalf("Get failed: %v", err)
	}

	// Write to Disk
	outFile, err := os.Create(*out)
	if err != nil {
		log.Fatal(err)
	}
	defer outFile.Close()

	n, err := io.Copy(outFile, result)
	if err != nil {
		log.Fatalf("Copy failed: %v", err)
	}

	info, _ := result.Info()
	fmt.Printf("Download Complete: %d bytes (Meta Size: %d)\n", n, info.Size)
}
