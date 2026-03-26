# Build the Go binary.
FROM golang:1.25 AS build-stage

WORKDIR /app

# Copy module files.
COPY go.mod ./

# Download dependencies.
RUN go mod download

# Copy application source code.
COPY . .

# Build application binary.
RUN go build -o api ./cmd/api

# Run the binary in a small image.
FROM debian:stable-slim

WORKDIR /app

# Install trusted certificates.
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/*

# Copy built binary.
COPY --from=build-stage /app/api ./api

# Expose application port.
EXPOSE 8080

# Start application.
CMD ["./api"]