# hotreload

hotreload is a small CLI tool for Go projects that automatically reloads your server when files change.

It watches a directory, rebuilds the project whenever code is updated, and restarts the running process. The goal is to make development smoother while still handling real world issues like editor save behavior, stuck processes, and repeated crashes.

## Quick Start

```bash
# build the CLI
make build

# run the demo server with hot reload enabled
make run-demo

# open another terminal and edit testserver/main.go
# once you save the file, the server restarts automatically in about 500ms
curl http://localhost:8080/
