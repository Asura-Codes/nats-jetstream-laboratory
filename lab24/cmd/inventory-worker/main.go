package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/nats-io/nats.go"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
)

func initTracer() *sdktrace.TracerProvider {
	exporter, err := otlptracehttp.New(context.Background(), otlptracehttp.WithEndpoint("localhost:4318"), otlptracehttp.WithInsecure())
	if err != nil {
		log.Fatal(err)
	}
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceNameKey.String("inventory-worker"),
		)),
	)
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.TraceContext{})
	return tp
}

func main() {
	tp := initTracer()
	defer tp.Shutdown(context.Background())

	nc, err := nats.Connect(nats.DefaultURL)
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Close()

	tracer := otel.Tracer("inventory-worker")

	// Subscribe
	sub, _ := nc.SubscribeSync("orders.created")
	fmt.Println("Waiting for orders...")

	for {
		msg, err := sub.NextMsg(10 * time.Second)
		if err != nil {
			break
		}

		// 1. Extract Context from Headers
		ctx := otel.GetTextMapPropagator().Extract(context.Background(), headerCarrier(msg.Header))

		// 2. Start Child Span
		_, span := tracer.Start(ctx, "reserve_stock")
		fmt.Printf("Processing: %s (TraceID: %s)\n", string(msg.Data), span.SpanContext().TraceID())

		time.Sleep(50 * time.Millisecond) // Sim work
		span.End()
	}
}

// headerCarrier lets OpenTelemetry write to and read from the header of a NATS message.
// The names stay in small letters. propagation.HeaderCarrier would change them to "Traceparent",
// and the NATS server changes them back to small letters, so that the receiver finds nothing.
type headerCarrier nats.Header

func (h headerCarrier) Get(key string) string { return nats.Header(h).Get(key) }
func (h headerCarrier) Set(key, value string) { nats.Header(h).Set(key, value) }
func (h headerCarrier) Keys() []string {
	var keys []string
	for k := range h {
		keys = append(keys, k)
	}
	return keys
}
