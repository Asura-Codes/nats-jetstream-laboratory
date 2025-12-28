# Lab 20: Calculate a balance from events

The stream stores every booking. The balance is not stored, but calculated.

## Key points

- Events are only added, never changed.
- The viewer reads the stream from the start and adds up the bookings.
- Writing and reading are separate programs.

## Output

```text
[LEDGER APPEND] ACC-202: CREDIT 449.00
[LEDGER APPEND] ACC-101: DEBIT 142.00
Summary: Processed 15 events.
ACC-202    | $1091.00
ACC-101    | $-370.00
```

## Notes

The bookings are random, so your numbers differ and can be negative. The amounts are floating point numbers to keep the
code short. Real money needs whole cents.
