# Lab 29: Create resources for new customers

A small web API creates a stream for every new customer.

## Key points

- `POST /provision` creates a stream with subjects such as `tenants.AcmeCorp.>`.
- The stream keeps at most 100 messages, so one customer cannot fill the server.
- Names alone do not separate customers. All of them use the same account here.

## Output

```text
[API] Stream Created: TENANT_AcmeCorp (Subjects: [tenants.AcmeCorp.>])
[TENANT AcmeCorp] Received endpoint: tenants.AcmeCorp.data
 -> Published: Data-1
[TENANT AcmeCorp] Attempting to write to 'OtherCorp'...
 -> Not stored: nats: no response from stream
```

## Notes

The last message fails only because `OtherCorp` has no stream yet. Real separation needs an account per customer, see
lab 21. The API itself has no login.
