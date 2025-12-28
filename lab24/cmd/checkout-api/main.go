package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/nats-io/nats.go"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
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
			semconv.ServiceNameKey.String("checkout-api"),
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

	tracer := otel.Tracer("checkout-api")

	fmt.Println("Starting Checkout Transaction...")

	// 1. Start Trace
	ctx, span := tracer.Start(context.Background(), "checkout_process")
	span.SetAttributes(attribute.String("user.id", "u-123"))
	defer span.End()

	// Simulate work
	time.Sleep(100 * time.Millisecond)

	// 2. Propagate to NATS
	msg := nats.NewMsg("orders.created")
	msg.Data = []byte("Order #999")

	// Inject Traceparent into NATS Headers
	otel.GetTextMapPropagator().Inject(ctx, headerCarrier(msg.Header))

	err = nc.PublishMsg(msg)
	if err != nil {
		span.RecordError(err)
		log.Fatal(err)
	}

	fmt.Println("Order Published with Trace Context.")
	// Wait for export
	time.Sleep(2 * time.Second)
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
