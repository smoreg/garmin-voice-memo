BIN := gvmemo
PREFIX ?= $(HOME)/bin

.PHONY: build test lint install clean

build:
	go build -o $(BIN) .

test:
	go test ./...

lint:
	go vet ./...
	gofmt -l .

install: build
	mkdir -p $(PREFIX)
	cp $(BIN) $(PREFIX)/$(BIN)

clean:
	rm -f $(BIN)
