# Lab 16: Read from a copy

A mirror copies a stream. The reader uses the copy and leaves the original alone.

## Key points

- `ORDERS_MIRROR` follows `ORDERS_PRIMARY` by itself.
- The original is stored on disk, the copy in memory.
- The reader waits for the original before it creates the mirror. A mirror of a missing stream is accepted, but it can
  stay empty for a long time.
- A mirror is read-only. New messages go to the original.

## Output

```text
Waiting for Primary Stream (ORDERS_PRIMARY)...
Mirror Stream 'ORDERS_MIRROR' created (Sourcing from ORDERS_PRIMARY).
[MIRROR READ] Order-1
[MIRROR READ] Order-2
```

## Notes

Both streams are on one server here. The load is divided only if the mirror is on another server.
