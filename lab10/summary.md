# Lab 10: Connect two regions

A subscriber in London receives events that were published in New York.

## Key points

- Each region is a cluster of its own. A gateway connects them.
- New York sends a message to London only if somebody there wants it.
- The programs know only the server of their own region.

## Output

```text
Connected to nats://localhost:5222. Waiting for global orders...
[RCV] Event #1 from NYC (via orders.us)
[RCV] Event #2 from NYC (via orders.us)
[RCV] Event #3 from NYC (via orders.us)
```

## Notes

Both regions run on one computer here, so the lab does not show the delay of a real long-distance connection.
