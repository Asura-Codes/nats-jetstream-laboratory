# Lab 13: Collect data from branches

A branch reports its sales to its own server. The head office stores them.

## Key points

- The server of the branch is a leaf node and passes the messages on.
- The stream `HQ_SALES` at the head office stores everything under `sales.>`.
- A new branch needs no change at the head office.

## Output

```text
[HQ RCV] sales.branch-alpha | Sale 1: $110
[HQ RCV] sales.branch-alpha | Sale 2: $120
[HQ RCV] sales.branch-alpha | Sale 3: $130
```

## Notes

The branch does not store its sales. If the connection is down, they are lost, as in lab 11.
