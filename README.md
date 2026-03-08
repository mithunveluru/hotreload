# hotreload

A production-grade hot-reload CLI for Go projects. Watches a directory,
rebuilds on change, restarts the server — handling real-world edge cases
like editor quirks, stubborn processes, and crash loops.

## Quick Start

```bash
# Build the CLI
make build

# Run the included demo server with hot reload
make run-demo

# In another terminal, edit testserver/main.go and save — the server
# restarts automatically within ~500ms.
curl http://localhost:8080/
