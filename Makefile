# Project Makefile.
#
# Two ways to run the tests:
#
#   make test-docker    — zero local setup; builds a container image and runs
#                         the full suite inside Docker against dockerized
#                         Postgres + Kafka. This is the recommended flow and
#                         what CI / graders should use.
#
#   make test           — runs tests on your host Go toolchain against a
#                         Postgres at $POSTGRES_DSN (typically the one started
#                         by `make infra`). Faster for iterating locally.
#
# Other targets:
#   make proto          — regenerate Go code from proto files (needs protoc)
#   make build          — build all three services
#   make infra          — start Postgres + Kafka in Docker (no tests)
#   make infra-down     — tear them down

GOPATH_EXT   ?= /root/go:/usr/share/gocode
POSTGRES_DSN ?= postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable
COMPOSE      := docker compose -f deployments/docker-compose.yml

export GOPATH := $(GOPATH_EXT)
export GO111MODULE := off
export POSTGRES_DSN := $(POSTGRES_DSN)

.PHONY: proto build test test-unit test-docker test-docker-clean \
        infra infra-down clean

proto:
	protoc --go_out=. --go_opt=paths=source_relative \
	       --go-grpc_out=. --go-grpc_opt=paths=source_relative \
	       proto/posts/posts.proto proto/stats/stats.proto

build:
	go build ./...

# Host-side test run. Assumes a Postgres is reachable at $POSTGRES_DSN.
test:
	go test -timeout 120s ./...

# Unit-only: integration packages skip when POSTGRES_DSN is empty.
test-unit:
	POSTGRES_DSN= go test -short ./posts-service/... ./stats-service/... ./users-service/...

# --- Docker-based test run ---
#
# This is the self-contained flow: it builds the test image, spins up
# Postgres and Kafka, waits for them to be healthy, runs `go test ./...`
# in a container, prints the results, and tears everything down.
#
# The heavy lifting is in scripts/test-docker.sh because the orchestration
# (wait-for-healthy, run one-off, capture exit code, always cleanup) needs
# shell features (trap, loop) that don't belong in a single-line Make
# recipe. See that script for the full rationale.
test-docker:
	@bash scripts/test-docker.sh

# Manual cleanup in case test-docker was interrupted. Use the same project
# name (-p promo-system) that scripts/test-docker.sh uses, otherwise this
# target won't find the containers it's trying to remove.
test-docker-clean:
	docker compose -f deployments/docker-compose.yml -p promo-system \
	    --profile testing down -v --remove-orphans

infra:
	# Postgres seeds users/posts/stats databases on first boot via
	# deployments/pg-init/*.sql; no separate init step needed.
	$(COMPOSE) up -d postgres kafka

infra-down:
	$(COMPOSE) down -v

clean:
	find . -name '*.pb.go' -delete
	find . -name '*_grpc.pb.go' -delete
