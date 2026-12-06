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
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/rpibridge ./cmd/rpibridge

FROM alpine:3.21
RUN apk add --no-cache ca-certificates
COPY --from=build /out/rpibridge /usr/local/bin/rpibridge
COPY --from=web /app/web/dist /srv/web
ENV ADDR=:8082 WEB_DIR=/srv/web
EXPOSE 8082
ENTRYPOINT ["rpibridge", "server"]
