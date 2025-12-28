# Lab 22: Copy a stream to three servers

The stream is on three servers. One stops, and the publisher continues.

## Key points

- With `Replicas: 3`, two servers must store a message before it is confirmed.
- If the leader of the stream stops, the others choose a new one.
- The script stops the server that the publisher is connected to.

## Output

```text
[PUB] Msg 5 (Seq: 5, Node: nats://localhost:4221)
[PUB] Msg 6 (Seq: 6, Node: nats://localhost:4222)
```

## Notes

Sometimes one publish ends with `context deadline exceeded` while a leader is chosen. The message may be stored
all the same; only the confirmation is missing. A real program must send it again and use `Nats-Msg-Id` (lab 3), so
that it is not stored twice.
