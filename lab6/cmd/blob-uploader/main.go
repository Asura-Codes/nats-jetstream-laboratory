package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

func main() {
	url := flag.String("url", nats.DefaultURL, "NATS URL")
	file := flag.String("file", "", "File path to upload")
	name := flag.String("name", "", "Object name (defaults to filename)")
	flag.Parse()

	if *file == "" {
		log.Fatal("Please provide -file")
	}
	if *name == "" {
		*name = *file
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

	// Create Object Store
	obs, err := js.CreateOrUpdateObjectStore(ctx, jetstream.ObjectStoreConfig{
		Bucket: "ASSETS",
	})
	if err != nil {
		log.Fatalf("OS setup failed: %v", err)
	}

	// Open File
	f, err := os.Open(*file)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Uploading '%s' (%d bytes) as '%s'...\n", *file, info.Size(), *name)
	start := time.Now()

	// Put Object
	meta, err := obs.Put(ctx, jetstream.ObjectMeta{Name: *name}, f)
	if err != nil {
		log.Fatalf("Upload failed: %v", err)
	}

	fmt.Printf("Upload Complete!\n")
	fmt.Printf(" - Name: %s\n", meta.Name)
	fmt.Printf(" - Size: %d bytes\n", meta.Size)
	fmt.Printf(" - Time: %v\n", time.Since(start))
}
