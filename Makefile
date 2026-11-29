.PHONY: test, tidy, build

test:
	go test ./...

tidy:
	go mod tidy

build:
	go build -o bin/martianrobots ./cmd/martianrobots
