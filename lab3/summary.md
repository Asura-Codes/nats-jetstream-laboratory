# Lab 3: Store messages and skip duplicates

A loader sends orders from a CSV file to a stream. One order is in the file twice.

## Key points

- A stream stores all messages whose subject matches, here `orders.>`.
- The loader sets the header `Nats-Msg-Id` to the order number.
- The server remembers these numbers for five minutes and does not store the same number again.

## Output

```text
[OK]   Published Order: 1001 (Seq: 1)
[OK]   Published Order: 1002 (Seq: 2)
[OK]   Published Order: 1003 (Seq: 3)
[SKIP] Duplicate Order: 1001
[OK]   Published Order: 1004 (Seq: 4)
```

## Notes

After the five minutes the same number is accepted again. Lab 30 looks at this more closely.
