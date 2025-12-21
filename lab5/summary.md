# Lab 5: Change settings while a program runs

A program watches a key-value bucket and sees every change at once.

## Key points

- A bucket stores values under keys such as `app.theme`. It is built on a stream.
- `kv.Watch` first delivers the current values and then every change.
- A deleted key arrives as an entry with its own revision, not as an empty value.

## Output

```text
[CONFIG UPDATE] Key: app.theme | Val: light | Rev: 1
[CONFIG UPDATE] Key: app.features.beta | Val: true | Rev: 2
[CONFIG UPDATE] Key: app.theme | Val: [deleted] | Rev: 3
```

## Notes

This bucket keeps only the last value of a key. Set `History` to keep older ones.
