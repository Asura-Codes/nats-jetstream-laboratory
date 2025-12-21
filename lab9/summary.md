# Lab 9: Survive the loss of a server

Three servers form a cluster. One of them stops while messages are flowing.

## Key points

- A message can be published on one server and received on another.
- The subscriber is connected to `n1`. When it stops, the client connects to the next address on its list.
- The script waits until every server knows the two others. Without this a message can get lost at the start.

## Output

```text
[RCV] Msg-6 (from nats://localhost:4222)
Disconnected: EOF
Reconnected to nats://localhost:4223
[RCV] Msg-7 (from nats://localhost:4223)
```

## Notes

In this run no message was lost, but Core NATS does not promise that. Lab 22 stores the messages on several servers.
