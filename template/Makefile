.PHONY: all fmt vet lint test race cover bench fuzz build tidy vuln naming check docker run pprof-cpu pprof-heap

GO      ?= go
BIN     ?= bin
PKG     := ./...
MODULE  := github.com/example/go-fullstack-template

# Mặc định chạy im lặng và fail sớm. Đây là cổng mà AI cũng phải chạy qua.
all: fmt vet lint test build

fmt:
	$(GO) run mvdan.cc/gofumpt@latest -l -w .

vet:
	$(GO) vet $(PKG)

lint:
	golangci-lint run

test:
	$(GO) test $(PKG)

race:
	$(GO) test -race -count=1 $(PKG)

cover:
	$(GO) test -coverprofile=cover.out $(PKG)
	$(GO) tool cover -func=cover.out | grep total:

bench:
	$(GO) test -run '^$$' -bench . -benchmem -count=10 $(PKG) > bench.txt

fuzz:
	$(GO) test -run '^$$' -fuzz FuzzCreateEmail -fuzztime 30s ./internal/httpapi

build:
	$(GO) build -trimpath -ldflags "-s -w" -o $(BIN)/api.exe ./cmd/api

tidy:
	$(GO) mod tidy

vuln:
	$(GO) run golang.org/x/vuln/cmd/govulncheck@latest $(PKG)

# namingcheck là module riêng trong ../checks
naming:
	$(GO) run ../checks/namingcheck .

check: fmt vet lint naming test build

docker:
	docker build -t api:dev .

run:
	$(GO) run ./cmd/api -addr :8080 -pprof localhost:6060

pprof-cpu:
	go tool pprof -http=:8081 http://localhost:6060/debug/pprof/profile?seconds=30

pprof-heap:
	go tool pprof -http=:8081 http://localhost:6060/debug/pprof/heap
