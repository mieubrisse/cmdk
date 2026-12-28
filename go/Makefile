.PHONY: build test clean

BINARY_NAME := cmdk

build:
	go build -o $(BINARY_NAME) .

test:
	go test ./...

clean:
	rm -f $(BINARY_NAME)
