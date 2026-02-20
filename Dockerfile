# Build stage
FROM golang:1.24-alpine AS builder

WORKDIR /app
COPY go.mod ./
COPY main.go ./
RUN go build -o whostname .

# Run stage
FROM alpine:3.21.6

RUN apk add --no-cache wget

WORKDIR /app
COPY --from=builder /app/whostname .

EXPOSE 8080

ENTRYPOINT ["./whostname"]

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -qO- http://localhost:8080/health || exit 1
