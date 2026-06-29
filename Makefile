.PHONY: build run test docker-up docker-down proto clean

BINARY_NAME=server

build:
	go build -o $(BINARY_NAME) ./cmd/server

run: build
	./$(BINARY_NAME)

test:
	go test -v -race ./...

docker-up:
	docker-compose -f deployments/docker-compose.yaml up -d

docker-down:
	docker-compose -f deployments/docker-compose.yaml down

proto:
	export PATH="$$PATH:$$HOME/go/bin" && protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative api/proto/v1/shortener.proto

clean:
	rm -f $(BINARY_NAME)
	rm -f build_test
