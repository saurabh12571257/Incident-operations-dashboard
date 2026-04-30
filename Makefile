SHELL := /bin/zsh

.PHONY: dev-backend dev-frontend test lint build sample load-test format

dev-backend:
	cd backend && go run ./cmd/api

dev-frontend:
	cd frontend && npm run dev

test:
	cd backend && go test ./...

lint:
	cd backend && go vet ./...
	cd frontend && npm run lint

build:
	cd backend && go build ./...
	cd frontend && npm run build

sample:
	cd backend && go run ./cmd/simulate -input ../samples/failure-burst.json

load-test:
	cd backend && go run ./cmd/loadgen -target http://localhost:8080/api/v1/signals -workers 20 -requests 200 -batch-size 50

format:
	cd backend && gofmt -w $$(find . -name '*.go')
	cd frontend && npm run format
