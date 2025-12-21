# Lab 1: Start a server and connect

A Go program connects to a NATS server in Docker and reports what it finds.

## Key points

- `nats.Connect` opens the connection. `nc.RTT()` measures the time for one round trip.
- JetStream is the part of NATS that stores messages. It is off by default and turned on in `jetstream.conf`.
- `js.AccountInfo()` shows whether JetStream is available.

## Output

```text
--- Connection Successful ---
Connected URL: nats://127.0.0.1:4222
Server Ver:    <version>
Round Trip:    515.6µs
JetStream:     Active (Memory: 0/-1 bytes)
```

## Notes

`-1` means that the account has no limit of its own. The server still has the limits from `jetstream.conf`.
