# Lab 12: Choose a leader

Two programs want to be the leader. Only one may be, and the other takes over after a crash.

## Key points

- `kv.Create` succeeds only if the key does not exist. The winner is the leader.
- The key expires after five seconds. The leader renews it every two seconds.
- `kv.Update` with the last revision fails if somebody else changed the key.

## Output

```text
[CANDIDATE-1] I AM THE LEADER (Rev: 1)
[CANDIDATE-1] Renewed Lease (Rev: 2)
[CANDIDATE-2] Follower. Leader is: CANDIDATE-1
[CANDIDATE-2] I AM THE LEADER (Rev: 5)
```

## Notes

A leader that hangs for more than five seconds can believe that it still leads. Work that must never run twice needs an
extra check, for example of the revision.
