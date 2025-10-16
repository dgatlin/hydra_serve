# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /build

# Install dependencies
RUN apk add --no-cache git make

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -ldflags="-w -s" -o gateway ./cmd/gateway

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/gateway .

# Create non-root user
RUN addgroup -g 1000 hydra && \
    adduser -D -u 1000 -G hydra hydra && \
    chown -R hydra:hydra /app

USER hydra

EXPOSE 8080 9090 2112

ENTRYPOINT ["./gateway"]

