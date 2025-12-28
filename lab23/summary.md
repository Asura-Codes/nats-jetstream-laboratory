# Lab 23: NATS in the browser

A web page receives messages directly from the NATS server over a WebSocket.

## Key points

- The Go program uses port 4222, the page uses the WebSocket port 9222.
- The page subscribes to `updates.time` with the library `@nats-io/nats-core`.
- Messages are shown as text, never as HTML. Otherwise a message could run a script.

## Output

```text
Connecting to ws://localhost:9222...
Connected. Subscribing to 'updates.time'...
[RECEIVED] Server Time: <time>
```

## Notes

Open http://localhost:8080 after the start and stop the lab with Ctrl+C. The page loads the library from the internet.
The WebSocket is not encrypted here.
