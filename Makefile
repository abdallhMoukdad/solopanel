SHELL := /bin/bash

.PHONY: api worker migrate test fmt lint web-dev web-build build-release integration-smoke installer-matrix

api:
	cd backend && go run ./cmd/panel-api

worker:
	cd backend && go run ./cmd/panel-worker

migrate:
	cd backend && go run ./cmd/panel-migrate

test:
	cd backend && go test ./...

fmt:
	cd backend && gofmt -w ./cmd ./internal

lint:
	cd backend && golangci-lint run

web-dev:
	cd frontend && npm run dev

web-build:
	cd frontend && npm run build

build-release:
	./scripts/build-release.sh

integration-smoke:
	./scripts/integration-smoke.sh

installer-matrix:
	./scripts/installer-matrix.sh
