.PHONY: stop
stop:
	podman-compose down

.PHONY: start
start:
	podman-compose up -f dev/docker-compose.yml -d --build

.PHONY: support
support:
	podman-compose up -f dev/docker-compose.yml -d db prometheus

.PHONY: build
build:
	podman build -t multi-tenant-pipeline -f Dockerfile .

.PHONY: test
test:
	go test -v ./... --race
