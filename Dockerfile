# syntax=docker/dockerfile:1

# ==========================================
# Stage 1: Builder (Compile API & Worker)
# ==========================================
FROM golang:1.25-alpine AS builder

WORKDIR /src

RUN apk add --no-cache ca-certificates tzdata

# Cache Go modules layer
COPY go.mod go.sum ./
RUN go mod download && go mod verify

# Copy source code
COPY . .

# Build static binaries for API and Worker
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api \
    && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/worker ./cmd/worker

# ==========================================
# Stage 2: Shared Minimal Runtime Base
# ==========================================
FROM alpine:3.21 AS runtime-base

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S appgroup \
    && adduser -S -G appgroup appuser

WORKDIR /app

ENV TZ=Asia/Jakarta \
    GIN_MODE=release

USER appuser

# ==========================================
# Target: Background Worker
# ==========================================
FROM runtime-base AS worker

COPY --from=builder --chown=appuser:appgroup /out/worker /app/worker

ENTRYPOINT ["/app/worker"]

# ==========================================
# Target: REST API (default target)
# ==========================================
FROM runtime-base AS api

COPY --from=builder --chown=appuser:appgroup /out/api /app/api

EXPOSE 8080

ENTRYPOINT ["/app/api"]
