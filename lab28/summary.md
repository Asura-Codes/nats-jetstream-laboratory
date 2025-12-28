# Lab 28: Continue at a second site

East is the main site, West has a copy of the orders. East stops and West takes over.

## Key points

- Each site has its own JetStream with its own domain. A leaf node connects them.
- `ORDERS_MIRROR` in the West copies `ORDERS` from the domain `EAST`.
- Without the mirror setting, the copy becomes a normal stream that accepts new orders.

## Output

```text
[WEST] The mirror has all 5 orders.
[WEST] East is offline. The mirror still has 5 orders.
[WEST] The mirror is now a normal stream.
[WEST] Stored: Order-6 (Seq: 6)
```

## Notes

The copy runs in the background. Orders that were not copied before the failure are missing in the West. When East
returns, both sites have different data. Somebody has to decide how to join them.
