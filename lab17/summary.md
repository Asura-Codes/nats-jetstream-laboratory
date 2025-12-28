# Lab 17: A server inside your program

The program starts a NATS server itself. No container is needed.

## Key points

- The server is a Go package: `github.com/nats-io/nats-server/v2/server`.
- Port `-1` lets the system choose a free port.
- This is useful for tests and small devices.

## Output

```text
--- Embedded NATS Server Started at nats://127.0.0.1:<port> ---
[APP] Received: Internal Event 1
[APP] Received: Internal Event 2
--- Shutting Down ---
```

## Notes

The server lives as long as the program. Without JetStream nothing is stored.
