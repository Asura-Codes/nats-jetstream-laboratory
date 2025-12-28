# Lab 18: Users without a password list

The server checks signed tokens (JWT) instead of names and passwords.

## Key points

- The operator signs accounts, an account signs its users.
- The server knows the operator and the accounts, but has no list of users.
- `user.creds` holds the token and the private key of the user.

## Output

```text
Generated Operator: LabOperator
Generated Account:  DevAccount (ID: <account id>)
Generated User:     Alice (Signed by DevAccount)
Successfully authenticated via JWT!
```

## Notes

The lab creates new keys in every run and does not store them safely. In real use, keep the operator key offline. The
tool `nsc` does this work.
