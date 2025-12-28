# Lab 19: Receive MQTT messages

An MQTT device sends temperatures. A NATS program receives them.

## Key points

- The NATS server also speaks MQTT on port 1883.
- The topic `sensors/temperature` becomes the subject `sensors.temperature`.
- MQTT in NATS needs JetStream.

## Output

```text
[MQTT PUB] 21.36 C
[NATS RCV] Received Data: 21.36 C
```

## Notes

NATS supports MQTT 3.1.1, not version 5.
