# Lab 7: Build a small service

A calculator answers requests. It uses the service package of the NATS client.

## Key points

- `nc.Request` sends a message and waits for one answer.
- `micro.AddService` registers the service with a name, a version and an ID.
- The group `math` gives the endpoints the subjects `math.add` and `math.sub`.

## Output

```text
Service 'MathService' (ID: <id>) started.
[ADD] 10 + 5 = 15
[SUB] 100 - 1 = 99
[ADD] 40 + 2 = 42
```

## Notes

The service also answers on `$SRV.PING`, so other programs can find it without a list of addresses.
