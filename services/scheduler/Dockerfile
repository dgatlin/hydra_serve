# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /build

RUN apk add --no-cache git make

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -ldflags="-w -s" -o scheduler ./cmd/scheduler

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

COPY --from=builder /build/scheduler .

RUN addgroup -g 1000 hydra && \
    adduser -D -u 1000 -G hydra hydra && \
    chown -R hydra:hydra /app

USER hydra

EXPOSE 50051 2112

ENTRYPOINT ["./scheduler"]

