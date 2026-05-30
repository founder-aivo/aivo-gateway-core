# STAGE 1: Compile Go binary
FROM golang:1.25-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-w -s" \
    -o aivo-core-engine ./cmd/api/main.go

# STAGE 2: Distroless runtime — no OS attack surface
FROM gcr.io/distroless/static-debian12:latest-amd64
WORKDIR /

COPY --from=builder /app/aivo-core-engine /aivo-core-engine
COPY --from=builder /app/db/migrations  /db/migrations

EXPOSE 3000   # Fiber public REST
EXPOSE 50051  # gRPC internal

ENTRYPOINT ["/aivo-core-engine"]