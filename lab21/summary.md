# Lab 21: Share a service between accounts

Two accounts cannot see each other. One of them offers a single service to the other.

## Key points

- An account has its own subjects. The same name in two accounts means two different things.
- `PROVIDER` exports `weather.get`, `CONSUMER` imports it.
- The service answers only on this subject. Everything else stays private.

## Output

```text
Consumer App (CONSUMER) sending request...
[SERVICE] Received request for city: London
[CLIENT] Service Response: Weather in London: 22C, Sunny
```

## Notes

The export is public: every account of this operator may import it. Set `TokenReq` to allow only chosen accounts.
