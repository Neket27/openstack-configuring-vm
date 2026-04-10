.PHONY: run build test lint

run:
	@go run cmd/main.go \
		-password="${OS_PASSWORD}" \
		-image="${OS_IMAGE_ID}" \
		-flavor="${OS_FLAVOR_ID}" \
		-network="${OS_NETWORK_ID}"

build:
	@go build -o bin/openstack-cli cmd/main.go

test:
	@go test ./... -v -race -cover

lint:
	@golangci-lint run ./...