.PHONY: build run stop clean

BINARY_NAME=warung-bot
MAIN_GO_PATH=cmd/bot/main.go
LOG_FILE=/data/data/com.termux/files/home/.gemini/tmp/b15bd30cef43a511c8f30400482431afe5dc5c68b43/bot_output.log

build:
	@echo "Building $(BINARY_NAME)..."
	go build -o $(BINARY_NAME) $(MAIN_GO_PATH)
	@echo "$(BINARY_NAME) built."

run: build
	@echo "Stopping any existing $(BINARY_NAME) processes..."
	-pkill -f "./$(BINARY_NAME)" # Gracefully attempt to kill existing processes
	@echo "Running $(BINARY_NAME) in background. Output redirected to $(LOG_FILE)..."
	./$(BINARY_NAME) > $(LOG_FILE) 2>&1 &
	@echo "To view logs: tail -f $(LOG_FILE)"
	@echo "To stop: make stop"

stop:
	@echo "Stopping $(BINARY_NAME) process..."
	-pkill -f "./$(BINARY_NAME)" # Gracefully attempt to kill existing processes
	@echo "$(BINARY_NAME) stopped."

clean:
	@echo "Cleaning up..."
	rm -f $(BINARY_NAME)
	rm -f $(LOG_FILE)
	@echo "Clean up complete."
