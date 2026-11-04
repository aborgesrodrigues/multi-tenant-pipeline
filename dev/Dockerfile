FROM golang:1.26-alpine AS builder
WORKDIR /build
RUN apk add gcc git libc-dev

# Caching go dependencies.
COPY go.mod go.sum /
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd

# Must match the alpine version used in the builder stage for Dynatrace
# to instrument correctly.
FROM alpine:latest
WORKDIR /usr/local/bin/
EXPOSE 8080

COPY --from=builder /build/server .
# Prefer ENTRYPOINT over CMD and exec form over shell form for reasons documented at:
# https://docs.docker.com/engine/reference/builder/#entrypoint
ENTRYPOINT ["./server"]
