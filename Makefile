.PHONY: help list clean deps start run-all test test-bench test-specific
VALID_DEMOS := downloader cancel cancel-ctx multi-thread race race-wg
DEMO_NAMES := $(subst $(space),|,$(VALID_DEMOS))

help:
	@echo "Available commands:"
	@echo "  make start <demo>     - Run a demo with race detection"
	@echo "  make test             - Run all tests with race detection"
	@echo "  make test-bench       - Run tests and benchmarks"
	@echo "  make list             - List available demos"
	@echo "  make run-all 		   - Run all demos with race detection"
	@echo ""
	@echo "Available demos: $(VALID_DEMOS)"

list:
	@echo "Available demos:"
	@for demo in $(VALID_DEMOS); do echo "  - $$demo"; done

# Validate argument function
define validate_demo
	$(if $(filter $(1),$(VALID_DEMOS)),,$(error Invalid demo: $(1). Valid options: $(VALID_DEMOS)))
endef

start:
	@$(if $(arg),,$(error Usage: make start arg=<demo> or make <demo>. Run 'make list' to see available demos))
	@$(call validate_demo,$(arg))
	@echo "🚀 Running demo: $(arg)"
	go run -race main.go $(arg)

test:
	@echo "🧪 Running tests with race detection"
	go test -race ./demos -v

test-bench:
	@echo "🧪 Running tests and benchmarks"
	go test -race ./demos -v -bench=.

test-specific:
	@$(if $(name),,$(error Usage: make test-specific name=<TestName>))
	@echo "🧪 Running specific test: $(name)"
	go test -race ./demos -v -run $(name)

clean:
	go clean
	go mod tidy

deps:
	go mod download
	go mod verify

run-all:
	@echo "🎯 Running all demos..."
	@for demo in $(VALID_DEMOS); do \
		echo ""; \
		echo "▶️  Running $$demo demo:"; \
		echo "----------------------------------------"; \
		go run -race main.go $$demo || echo "❌ $$demo failed"; \
		echo ""; \
	done
	@echo "✅ All demos completed"