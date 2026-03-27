build:
	go build -o bin/template-service ./cmd/service

fmt:
	gofmt -w $$(find . -name '*.go' -type f | sort)

fmt-check:
	test -z "$$(gofmt -l $$(find . -name '*.go' -type f | sort))"

vet:
	go vet ./...

test:
	go test ./...

test-race:
	go test -race ./...

tidy:
	go mod tidy

ci: fmt-check vet test-race

run:
	go run ./cmd/service

.PHONY: build fmt fmt-check vet test test-race tidy ci run
