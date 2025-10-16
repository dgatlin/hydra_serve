FROM golang:1.21-alpine AS builder
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o kvcache ./cmd/kvcache

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /build/kvcache .
RUN addgroup -g 1000 hydra && adduser -D -u 1000 -G hydra hydra && chown -R hydra:hydra /app
USER hydra
EXPOSE 50052 2113
ENTRYPOINT ["./kvcache"]

