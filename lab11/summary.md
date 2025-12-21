# Lab 11: A device that works offline

A sensor program contains its own NATS server. It keeps running when the central server is gone.

## Key points

- The embedded server connects to the hub as a leaf node.
- The sensor publishes to its own server, so the loss of the hub causes no error.
- The hub does not receive what was sent during the outage. A leaf node does not store messages.

## Output

```text
[HUB] sensors.temp: Reading 3
[HUB] --- offline ---
[HUB] --- online ---
[HUB] sensors.temp: Reading 11
```

## Notes

Readings 4 to 10 are missing at the hub. The sensor usually reconnects within a few seconds, but it can take half a
minute; then more readings are missing. To keep them, the device needs a JetStream stream of its own. Lab 28 copies
a stream between two servers.
