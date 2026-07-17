# Backend Dockerfile - Go Kratos multi-stage build
FROM golang:1.25-alpine AS builder

WORKDIR /build

# Copy go mod files first for caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server ./cmd/server

# Final stage
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -g '' appuser

WORKDIR /app

COPY --from=builder /app/server /app/server
# config.yaml ships without secrets; JWT_SECRET/DB_SOURCE come from env.
COPY configs/ /app/configs/

USER appuser

EXPOSE 8000

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s \
  CMD wget -qO- http://127.0.0.1:8000/api/v1/scores/leaderboard || exit 1

CMD ["/app/server", "-conf", "configs"]
