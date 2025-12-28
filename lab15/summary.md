# Lab 15: Encrypt the connection

Two chat programs talk over TLS. The lab creates its own certificates.

## Key points

- `cert-gen` creates a certificate authority and a server certificate for `localhost`.
- The client trusts only this authority (`nats.RootCAs`) and checks the server.
- The code for sending and receiving does not change.

## Output

```text
Trusting CA: certs/ca-cert.pem
Secure Connection Established to tls://localhost:4443
[<time>] Bob: Hello Alice, this is Bob!
```

## Notes

Only the server shows a certificate. The server does not check who the client is; for that see labs 8 and 18.
