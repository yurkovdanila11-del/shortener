.PHONY: run build test vet fmt docker

run:
	go run ./cmd/shortener

build:
	go build -o bin/shortener ./cmd/shortener

test:
	go test -race -cover ./...

vet:
	go vet ./...

fmt:
	gofmt -s -w .

docker:
	docker build -t shortener .
