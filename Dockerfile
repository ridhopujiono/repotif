# syntax=docker/dockerfile:1

FROM golang:1.26-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY cmd/ ./cmd/
COPY internal/ ./internal/

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/repotif-api ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/repotif-seed ./cmd/seed

FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata wget \
    && addgroup -S repotif \
    && adduser -S -G repotif repotif \
    && mkdir -p /app/storage/uploads \
    && chown -R repotif:repotif /app

WORKDIR /app

COPY --from=builder --chown=repotif:repotif /out/repotif-api /app/repotif-api
COPY --from=builder --chown=repotif:repotif /out/repotif-seed /app/repotif-seed

USER repotif

EXPOSE 8080

HEALTHCHECK --interval=15s --timeout=5s --start-period=10s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8080/api/v1/health >/dev/null || exit 1

CMD ["/app/repotif-api"]
