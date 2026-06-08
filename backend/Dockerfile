# Backend builder
FROM golang:1.26-alpine AS builder
WORKDIR /app
RUN apk add --no-cache gcc musl-dev sqlite-dev
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 go build -ldflags="-s -w" -o server ./cmd/server
RUN CGO_ENABLED=1 go build -ldflags="-s -w" -o worker ./cmd/worker
RUN CGO_ENABLED=1 go build -ldflags="-s -w" -o seeder ./cmd/seeder

# API server
FROM alpine:3.19 AS server
RUN apk add --no-cache ca-certificates sqlite-libs
COPY --from=builder /app/server /usr/local/bin/server
COPY --from=builder /app/seeder /usr/local/bin/seeder
EXPOSE 8080
CMD ["server"]

# Worker
FROM alpine:3.19 AS worker
RUN apk add --no-cache ca-certificates sqlite-libs
COPY --from=builder /app/worker /usr/local/bin/worker
CMD ["worker"]
