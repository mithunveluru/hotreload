.PHONY: build build-demo run-demo test install clean

BINARY  := hotreload
BIN_DIR := bin

build:
	@mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/$(BINARY) ./cmd/hotreload
	@echo "Built → $(BIN_DIR)/$(BINARY)"

build-demo:
	@mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/server ./testserver
	@echo "Built → $(BIN_DIR)/server"

# Full demo: watches testserver/, rebuilds on change, restarts automatically.
run-demo: build
	./$(BIN_DIR)/$(BINARY) \
		--root ./testserver \
		--build "go build -o ./bin/server ./testserver" \
		--exec  "./bin/server"

test:
	go test -v -race ./...

install: build
	cp $(BIN_DIR)/$(BINARY) $(shell go env GOPATH)/bin/$(BINARY)
	@echo "Installed hotreload to GOPATH/bin"

clean:
	rm -rf $(BIN_DIR)

# Show usage example
help:
	@echo "Usage:"
	@echo "  ./bin/hotreload --root <dir> --build \"<cmd>\" --exec \"<cmd>\""
	@echo ""
	@echo "Example:"
	@echo "  make run-demo"
