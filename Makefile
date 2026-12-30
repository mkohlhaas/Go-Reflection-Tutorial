# Makefile for the Go Reflection Tutorial
#
# Per-lesson targets:
#   make run-01-foundations   Run lesson 1
#   make run-05-settability   Run lesson 5
#   ...
#
# General targets:
#   make run-all      Run every lesson in order
#   make test         Run go test across all lessons
#   make vet          Run go vet across all lessons
#   make build        Build (compile-check) all lessons
#   make fmt          Format all Go files with gofmt
#   make clean        Remove compiled binaries
#   make help         Show this help

LESSON_DIRS := $(wildcard lessons/*/)
LESSON_NAMES := $(patsubst lessons/%,%,$(LESSON_DIRS))
LESSON_NAMES := $(patsubst %/,%,$(LESSON_NAMES))

.PHONY: all run-all test vet build fmt clean help $(foreach name,$(LESSON_NAMES),run-$(name))

all: help

# Generate a per-lesson target for each lesson directory
define make_lesson_target
.PHONY: run-$(1)
run-$(1):
	@echo "=== Running lessons/$(1) ==="
	@go run "./lessons/$(1)"
endef
$(foreach name,$(LESSON_NAMES),$(eval $(call make_lesson_target,$(name))))

# Extra Lesson 3 example: pointer-receiver method sets
.PHONY: run-03-pointer-receiver
run-03-pointer-receiver:
	@echo "=== Running lessons/03-inspecting-types/pointer-receiver ==="
	@go run "./lessons/03-inspecting-types/pointer-receiver"

# Run every lesson in order
run-all:
	@echo "Running all $(words $(LESSON_DIRS)) lessons..."
	@for d in $(LESSON_DIRS); do \
		echo ""; \
		echo "========== $$d =========="; \
		go run "./$$d" || { echo "FAILED: $$d"; exit 1; }; \
	done
	@echo ""
	@echo "All lessons passed."

test:
	go test ./...

vet:
	go vet ./...

build:
	go build ./...

fmt:
	gofmt -w lessons/
	@echo "Formatted."

clean:
	go clean -cache
	@echo "Cleaned."

help:
	@echo "Go Reflection Tutorial"
	@echo "========================"
	@echo ""
	@echo "Per-lesson targets (run any lesson directly):"
	@for n in $(LESSON_NAMES); do \
		echo "  make run-$$n"; \
		if [ "$$n" = "03-inspecting-types" ]; then \
			echo "  make run-03-pointer-receiver   # Lesson 3 extra example"; \
		fi; \
	done
	@echo ""
	@echo "General targets:"
	@echo "  make run-all      Run every lesson in order"
	@echo "  make test         Run go test across all lessons"
	@echo "  make vet          Run go vet across all lessons"
	@echo "  make build        Compile-check all lessons"
	@echo "  make fmt          Format all Go files with gofmt"
	@echo "  make clean        Clean the Go build cache"
	@echo "  make help         Show this help"
	@echo ""
	@echo "Example:"
	@echo "  make run-13-laws     # runs lessons/13-laws"
	@echo "  make run-all         # runs all 15 lessons"
