.PHONY: stop
stop:
	docker-compose down

.PHONY: start
start:
	docker-compose up -d --build

.PHONY: support
support:
	docker-compose up -d db prometheus

.PHONY: build
build:
	docker build -t multi-tenant-pipeline -f Dockerfile .

.PHONY: test
test:
	go test -v ./... --race
