# Lab 2: Publish and subscribe

One program sends log messages, another one receives them. They do not know each other.

## Key points

- A subject is a name with parts, for example `logs.us-west.error`.
- `*` stands for exactly one part, `>` for one or more parts at the end.
- The subscriber chooses what it needs. The publisher does not change.

## Output

```text
[RCV] [logs.us-west.error] AppLog [1] - Something happened at <time>
[RCV] [logs.us-west.warn] AppLog [2] - Something happened at <time>
[RCV] [logs.us-west.error] AppLog [3] - Something happened at <time>
```

## Notes

The program chooses the levels at random, so yours differ.

This is Core NATS: messages are not stored. Whoever is not connected at that moment does not get them.
