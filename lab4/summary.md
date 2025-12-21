# Lab 4: Share work between workers

Two workers take orders from the same queue. Each order goes to one of them.

## Key points

- Both workers use the same durable consumer `PROCESSOR`, so they share the messages.
- With the work queue policy, a message is deleted after a worker confirms it with `Ack()`.
- `Term()` gives up on a message that can never be processed. `Nak()` asks for it again.

## Output

```text
[Worker-A] Received: Order-1
[Worker-A] Completed: Order-1
[Worker-A] Received: POISON
[Worker-A] !!! POISON DETECTED !!! Terminating message.
[Worker-B] Received: Order-2
[Worker-B] Completed: Order-2
```

## Notes

If a worker crashes before `Ack()`, the message is delivered again. A worker must be able to handle that.
