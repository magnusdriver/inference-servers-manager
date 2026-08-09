BINARY_SERVER := server
BINARY_CLIENT := client

.PHONY: all build server client clean

all: build

build: server client

server:
	go build -o $(BINARY_SERVER) ./cmd/server

client:
	go build -o $(BINARY_CLIENT) ./cmd/client

clean:
	rm -f $(BINARY_SERVER) $(BINARY_CLIENT)
