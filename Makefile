.PHONY: generate build run dev seed

generate:
	templ generate

build: generate
	go build -o receipt ./cmd/

run: build
	./receipt

dev:
	templ generate && go run ./cmd/
