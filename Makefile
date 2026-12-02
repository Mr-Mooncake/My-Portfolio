.PHONY: run build test clean

run:
	go run . -dev

build:
	go build -o bin/my-portfolio .

test:
	go test ./...

clean:
	rm -rf bin
