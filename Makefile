.PHONY: stop
stop:
	podman-compose -f dev/docker-compose.yml down

.PHONY: start
start:
	podman-compose -f dev/docker-compose.yml up -d --build

.PHONY: support
support:
	podman-compose -f dev/docker-compose.yml up -d db prometheus

.PHONY: build
build:
	podman build -t multi-tenant-pipeline -f ./dev/Dockerfile .

.PHONY: test
test:
	go test -v ./... --race
