# Lab 27: Divide data between servers

Clicks are divided into three streams. Each stream is on its own server.

## Key points

- A hash of the user name chooses the stream, so all clicks of a user are in one stream and stay in order.
- Each server has a tag. The placement of a stream asks for this tag.
- One processor reads each stream.

## Output

```text
Creating Stream CLICKS_0 -> Placement: shard-0
 -> stored on nats-1
[ROUTER] user-a -> clicks.1
[ROUTER] user-e -> clicks.0
[P1] Processing: Click from user-a (Event 0)
```

## Notes

Each stream has one copy. If its server stops, this part of the data is not available. Another number of partitions
sends users to other streams.
