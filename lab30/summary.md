# Lab 30: Send again without a duplicate

A program sends the same reservation twice. The stream stores it once.

## Key points

- Both messages have the same `Nats-Msg-Id`.
- The answer to the second one says `IsDuplicate: true` and gives the first sequence number.
- The worker asks for more messages and finds only one.

## Output

```text
 -> ACK: Seq 1
 -> ACK: Seq 1 (IsDuplicate: true)
[WORKER] Received Reservation: Product: Laptop, Qty: 1
Reservations in the stream: 1
```

## Notes

The server remembers an ID for two minutes in this lab. A worker can still receive a message twice if its `Ack` is
lost, so the worker has to check too.
