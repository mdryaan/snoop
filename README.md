# snoop

[![Go Version](https://img.shields.io/badge/go-1.22-blue.svg)](https://golang.org/dl/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/mdryaan/snoop)](https://goreportcard.com/report/github.com/mdryaan/snoop)
[![Tests](https://img.shields.io/badge/tests-passing-brightgreen.svg)](#)

> A blazing-fast local HTTP traffic inspector for debugging webhooks, API clients, and any HTTP traffic.

---

## Features

- 🔍 **Captures everything** — method, path, query params, headers, body, timestamp, response time
- 🎨 **Beautiful output** — colored terminal display with syntax-highlighted JSON bodies
- 📄 **JSON mode** — structured NDJSON output for piping into `jq` or log aggregators
- 🔄 **Replay** — re-send any saved request to a different target with filtering and delay
- 🔒 **Safe** — auto-masks `Authorization` and `Cookie` header values
- ⚡ **Zero config** — works out of the box; `snoop serve` is all you need
- 🌐 **CORS support** — `--cors` flag adds permissive CORS headers for browser testing
- 🛑 **Graceful shutdown** — SIGINT/SIGTERM handled cleanly
- 🧪 **CI-friendly** — `--output json` + `--save` makes request inspection scriptable

---

## Architecture

```mermaid
flowchart LR
    Client -->|HTTP Request| Server
    Server --> Middleware["Middleware\n(RequestID, CORS)"]
    Middleware --> Handler
    Handler --> Parser["Request\nParser"]
    Parser --> Sanitizer["Header\nSanitizer"]
    Sanitizer --> MultiLogger
    MultiLogger --> ConsoleLogger["Console\nLogger"]
    MultiLogger --> FileLogger["File\nLogger (NDJSON)"]
    Handler --> MemoryStore["Memory\nStore (ring buf)"]
    MemoryStore -.->|snoop replay| Replayer
    Replayer -->|HTTP| TargetServer["Target\nServer"]
```

---

## Installation

### From source

```bash
git clone https://github.com/mdryaan/snoop.git
cd snoop
make install
```

### Using `go install`

```bash
go install github.com/mdryaan/snoop@latest
```

---

## Quick Start

```bash
# Start on the default port (9000)
snoop serve

# Custom port, bind to all interfaces
snoop serve --port 8080 --host 0.0.0.0

# Output as JSON (great for piping to jq)
snoop serve --output json | jq .method

# Save all requests to a file
snoop serve --save requests.ndjson

# Always respond 201 with a JSON body
snoop serve --response-code 201 --response-body '{"ok":true}'
```

---

## Command Flags

### `snoop serve`

| Flag | Default | Description |
|------|---------|-------------|
| `--host` | `127.0.0.1` | Host address to bind to |
| `--port` | `9000` | Port to listen on |
| `--output` | `pretty` | Output format: `pretty` or `json` |
| `--save` | _(none)_ | Save requests to this NDJSON file |
| `--no-color` | `false` | Disable colored output |
| `--max-body` | `2048` | Maximum body bytes to display |
| `--ignore-paths` | _(none)_ | Comma-separated paths to skip (e.g. `/health,/ping`) |
| `--response-code` | `200` | HTTP status code to respond with |
| `--response-body` | _(empty)_ | Response body string |
| `--cors` | `false` | Add CORS headers to all responses |

### `snoop replay`

| Flag | Default | Description |
|------|---------|-------------|
| `--file` | _(required)_ | NDJSON file of captured requests |
| `--target` | _(required)_ | Target base URL |
| `--delay` | `0` | Delay between requests (e.g. `500ms`, `1s`) |
| `--filter` | _(none)_ | Only replay requests with this HTTP method |

---

## Webhook Testing

Point your webhook provider at snoop to inspect exactly what they send:

```bash
# 1. Start snoop
snoop serve --port 9000 --save webhooks.ndjson

# 2. Expose it publicly with ngrok (in another terminal)
ngrok http 9000

# 3. Configure your webhook provider to POST to the ngrok URL
#    e.g. https://abc123.ngrok.io/webhook

# 4. Trigger a webhook event and watch snoop print the full request
```

---

## CI / Scripted Usage

```bash
# Start snoop in background, send a request, capture output
snoop serve --port 9000 --output json --save /tmp/captured.ndjson &
SNOOP_PID=$!

sleep 0.5
curl -s -X POST http://localhost:9000/test \
  -H "Content-Type: application/json" \
  -d '{"key":"value"}'

kill $SNOOP_PID

# Inspect the captured request
cat /tmp/captured.ndjson | jq '{method, path, body}'
```

---

## Replay Workflow

```bash
# 1. Capture requests from a real client
snoop serve --save session.ndjson

# 2. Later, replay them against a new server
snoop replay --file session.ndjson --target http://localhost:3000

# 3. Replay only POST requests with a 200ms delay
snoop replay --file session.ndjson \
  --target http://localhost:3000 \
  --filter POST \
  --delay 200ms
```

---

## Shell Completion

```bash
# Bash
snoop completion bash > /etc/bash_completion.d/snoop

# Zsh
snoop completion zsh > "${fpath[1]}/_snoop"

# Fish
snoop completion fish | source
```

---

## License

[MIT](LICENSE) © 2024 mdryaan
