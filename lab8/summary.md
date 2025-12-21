# Lab 8: Users and permissions

A bank vault answers only users who are allowed to ask.

## Key points

- `auth.conf` lists the users and the subjects they may use.
- The teller may publish to `bank.withdraw` and read `_INBOX.>`, where answers arrive.
- The guest may connect, but do nothing else. The server refuses the request.

## Output

```text
Connected as guest. Attempting withdrawal...
nats: permissions violation: Permissions Violation for Publish to "bank.withdraw"
Transaction Failed: nats: timeout
Connected as teller. Attempting withdrawal...
Transaction Result: Approved
```

## Notes

The passwords are in plain text to keep the lab short, and the connection is not encrypted. See labs 15 and 18.
