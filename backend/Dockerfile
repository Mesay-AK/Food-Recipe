# syntax=docker/dockerfile:1
FROM golang:1.25-alpine AS builder

WORKDIR /src

# Dependencies first so this layer is cached until go.mod/go.sum change.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# CGO_ENABLED=0 gives a static binary; a glibc-linked one fails to start on alpine (musl).
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server


FROM alpine:3.21

# ca-certificates: outbound HTTPS to Chapa/Cloudinary. tzdata: correct time zones.
RUN apk add --no-cache ca-certificates tzdata \
 && addgroup -S app && adduser -S -G app -H -s /sbin/nologin app

COPY --from=builder /out/server /usr/local/bin/server

USER app

ENV GIN_MODE=release \
    BACKEND_PORT=8081
EXPOSE 8081

HEALTHCHECK --interval=15s --timeout=3s --start-period=10s --retries=3 \
  CMD wget -qO- "http://127.0.0.1:${BACKEND_PORT}/healthz" >/dev/null || exit 1

ENTRYPOINT ["server"]
