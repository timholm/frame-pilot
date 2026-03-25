.PHONY: build test clean

build:
	go build -o bin/frame-pilot ./...

test:
	go test ./...

clean:
	rm -rf bin/
