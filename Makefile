BINARY := tt
CMD    := ./cmd/tt

.PHONY: build test run clean

build:
	go build -o $(BINARY) $(CMD)

test:
	go test ./... -v

run:
	go run cmd/tt/main.go
	

clean:
	rm -f $(BINARY)
