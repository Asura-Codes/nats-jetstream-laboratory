# Lab 14: Watch the server

A program listens to the events that the server publishes about itself.

## Key points

- The events are on subjects below `$SYS`. Only users of the system account may read them.
- `CONNECT` and `DISCONNECT` report clients, `STATSZ` reports load and memory.
- The content is JSON.

## Output

```text
[SYS EVENT] Subject: $SYS.SERVER.<server id>.STATSZ
[SYS EVENT] Subject: $SYS.ACCOUNT.SYS.CONNECT
[SYS EVENT] Subject: $SYS.ACCOUNT.SYS.DISCONNECT
```

## Notes

The user and password in this lab are examples. The system account shows all clients, so protect it well.
