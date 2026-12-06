# syntax=docker/dockerfile:1
FROM node:22-alpine AS web
WORKDIR /app/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# Prebuild the agent for common boards; embedded and served at /download/...
# so `curl DOMAIN/install.sh` is fully self-hosted.
RUN mkdir -p internal/server/downloads && \
    GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o internal/server/downloads/rpibridge-linux-amd64 ./cmd/rpibridge && \
    GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o internal/server/downloads/rpibridge-linux-arm64 ./cmd/rpibridge && \
    GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o internal/server/downloads/rpibridge-linux-armv7 ./cmd/rpibridge && \
    cd internal/server/downloads && sha256sum rpibridge-linux-* > SHA256SUMS
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/rpibridge ./cmd/rpibridge

FROM alpine:3.21
RUN apk add --no-cache ca-certificates
COPY --from=build /out/rpibridge /usr/local/bin/rpibridge
COPY --from=web /app/web/dist /srv/web
COPY install.sh /srv/web/install.sh
ENV ADDR=:8082 WEB_DIR=/srv/web
EXPOSE 8082
ENTRYPOINT ["rpibridge", "server"]
