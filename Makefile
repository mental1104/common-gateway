.PHONY: init fmt test test-common build run docker-build docker-up docker-down update-common

init:
	git submodule update --init --recursive

test-common:
	test -f common/golang/go.mod
	go test -tags commonrepo ./...

fmt:
	gofmt -w ./cmd ./internal

test:
	go test ./...
	$(MAKE) test-common
	./scripts/test-cabi.sh

build:
	test -f common/golang/go.mod
	CGO_ENABLED=1 go build -tags commonrepo -trimpath -o bin/gateway ./cmd/gateway

run:
	GATEWAY_TOOLS_FILE=configs/tools.local.json go run ./cmd/gateway serve

docker-build:
	test -f common/golang/go.mod
	docker compose build

docker-up:
	docker compose up -d

docker-down:
	docker compose down

update-common:
	./scripts/update-common.sh main
