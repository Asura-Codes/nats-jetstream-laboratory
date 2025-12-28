# Lab 25: Save data and event together

A program saves a user and an event in one step. A second program publishes the event, even after a crash.

## Key points

- The event is stored in the same file as the user, in a list called outbox.
- The relay publishes the event and then marks it as sent.
- It crashes between these two steps. After the restart it publishes the event again.

## Output

```text
[CDC] Published to NATS: events.user.created (Seq: 1, Duplicate: false)
!!! CRASHING RELAY (Simulating Failure before DB Update) !!!
[CDC] Found unsent event: <event id>
[CDC] Published to NATS: events.user.created (Seq: 2, Duplicate: false)
[CDC] DB Updated (Marked events as sent).
```

## Notes

The event is published twice, so receivers must handle duplicates. A JSON file takes the place of the database here; a
real outbox needs a database transaction.
