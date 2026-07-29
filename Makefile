SHELL := /usr/bin/env bash

.PHONY: bootstrap check-fast check release-check test-go test-web test-e2e monitor-ci monitor-release

bootstrap:
	./scripts/bootstrap-dev.sh

check-fast:
	./scripts/preflight.sh --fast

check:
	./scripts/preflight.sh --full

release-check:
	./scripts/preflight.sh --release

test-go:
	go test ./...

test-web:
	pnpm -C frontend-v2 test:unit
	pnpm -C frontend-v2 typecheck

test-e2e:
	./scripts/test-behavior-profile-e2e.sh
	pnpm -C frontend-v2 test:e2e

monitor-ci:
	./scripts/monitor-actions.sh --workflow CI

monitor-release:
	./scripts/monitor-actions.sh --workflow Release
