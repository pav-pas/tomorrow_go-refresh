.PHONY: all build test fmt vet clean run

BIN := go-refresh

all: build

build:
	go build -o $(BIN) .

test:
	go test ./...

fmt:
	gofmt -w .

vet:
	go vet ./...

run: build
	./$(BIN) samples/sample1.in.txt result.txt

clean:
	rm -f $(BIN) result.txt
