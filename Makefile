.PHONY: run build test vet check clean

run:
	go run . -dev

build:
	go build -o bin/my-portfolio .

test:
	go test ./...

vet:
	go vet ./...

# Everything CI should run before a deploy.
check: vet test

clean:
	rm -rf bin
