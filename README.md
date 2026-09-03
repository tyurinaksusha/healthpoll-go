# healthpoll-go

Small Go poller for HTTP health endpoints. Reads an ini file, hits every
endpoint once per interval, prints a table. Nothing else.

## Quick start

```
go build -o healthpoll .
./healthpoll endpoints.ini --interval 5s
```

`endpoints.ini`:

```ini
# one section per target
[api]
url = http://127.0.0.1:8080/healthz
expect = 200
timeout = 2s

[db]
url = http://127.0.0.1:9001/health
expect = 204
```

Sample output:

```
NAME  STATE  CODE  LATENCY  DETAIL
api   ok     200   3ms
db    fail   -     2.01s    timeout
1/2 healthy
```

## Flags

| flag | default | meaning |
| --- | --- | --- |
| `--interval` | `5s` | pause between rounds |
| `--timeout` | `10s` | cap for a whole round |
| `--once` | `false` | run a single round and exit |
| `--json` | `false` | JSON object per round instead of a table |

## Config keys

| key | default | meaning |
| --- | --- | --- |
| `url` | required | absolute http(s) URL to probe |
| `expect` | `200` | status code counted as healthy |
| `timeout` | `5s` | per-request deadline |

Sections are independent. An unknown key fails the parse with the line
number, so a typo never turns into a silently skipped target.

## Exit codes

| code | meaning |
| --- | --- |
| `0` | round completed, healthy or not |
| `1` | bad flags, unreadable config, or parse error |

Endpoint failures land in the table, not the exit code, so a cron wrapper
can decide what counts as an outage.

## Tests

```
go vet ./...
go test ./...
```

Timeouts and status mismatches run against `httptest` servers, no network
needed. Config parsing is checked against inline ini text.
