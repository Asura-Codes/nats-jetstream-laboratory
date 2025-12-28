# Lab 24: Follow an order through two programs

OpenTelemetry connects the steps of two programs to one trace. Jaeger shows it.

## Key points

- The checkout writes the trace ID into the message header `traceparent`.
- The worker reads it and continues the same trace.
- Both steps have the same trace ID.

## Output

```text
checkout-api : checkout_process (TraceID: fdcb26a0db0620f2c3849acff38afa4a)
inventory-worker : reserve_stock (TraceID: fdcb26a0db0620f2c3849acff38afa4a)
```

## Notes

Start the lab with `./run.ps1 -Keep` to look at the trace in the browser at http://localhost:16686. The NATS
server writes the name of this header in small letters, so the programs use small letters too.
