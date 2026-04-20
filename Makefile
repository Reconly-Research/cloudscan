APP=cloudscan

.PHONY: build tidy test

build:
	go build -o bin/$(APP) ./cmd/cloudscan

tidy:
	go mod tidy

test:
	go test ./...
