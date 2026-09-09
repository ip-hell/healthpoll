# healthpoll

Polls HTTP health endpoints from an INI file and prints a compact status table. The tool is intentionally small: one request per endpoint per interval, JSON or table output, and no background daemon.

## Quick start

```sh
git clone https://github.com/ip-hell/healthpoll.git
cd healthpoll
go build -o healthpoll .
./healthpoll endpoints.ini --interval 5s
```

Create `endpoints.ini` with one `name = url` entry per line. Blank lines and lines starting with `#` or `;` are ignored.

```ini
# name = url
api = http://127.0.0.1:8080/health
worker = http://127.0.0.1:8081/health
```

## Flags

Usage: `healthpoll [flags] endpoints.ini`

| Flag | Default | Purpose |
| --- | --- | --- |
| `--interval` | `5s` | Delay between polling rounds |
| `--timeout` | `2s` | Per-request HTTP timeout |
| `--once` | `false` | Run one round and exit |
| `--json` | `false` | Print results as JSON instead of a table |

The process exits with code `0` after a completed round, even when individual endpoints are down. Usage and configuration errors exit with code `2`.

## Sample output

```text
$ ./healthpoll endpoints.ini --once
NAME    STATUS  CODE  LATENCY  ERROR
api     OK      200   12ms
worker  DOWN    0     2001ms   context deadline exceeded
```

JSON output keeps the same fields:

```json
[
  {
    "name": "api",
    "url": "http://127.0.0.1:8080/health",
    "status": "ok",
    "code": 200,
    "latency_ms": 12
  }
]
```

The status is `ok` for a 2xx response, `degraded` when the body reports a warning state, and `down` for non-2xx responses or request errors.

## Development

```sh
go test ./...
go vet ./...
```
