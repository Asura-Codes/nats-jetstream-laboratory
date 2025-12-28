# Lab 26: Undo a booking that failed halfway

A trip needs a flight and a hotel. If the hotel fails, the flight is cancelled.

## Key points

- One program, the orchestrator, runs the steps and stores its progress in a key-value bucket.
- After a crash it finds unfinished trips and cancels them. It leaves trips alone that changed in the last two seconds,
  because another orchestrator could still work on them.
- A cancellation counts only when the flight service confirms it. Otherwise the next start tries again.

## Output

```text
[SAGA <id 1>] Flight Booked. State Persisted.
[SAGA <id 1>] !!! CRASHING ORCHESTRATOR !!!
[RECOVERY] Found orphaned saga <id 1>. Rolling back...
[ROLLBACK <id 1>] Done.
[SAGA <id 2>] Hotel Failed. rolling back...
[ROLLBACK <id 2>] Done.
```

## Notes

One gap remains: a crash after the booking and before the state is stored. A real system stores the plan first. A
cancellation can also arrive twice, so it must be safe to repeat.
