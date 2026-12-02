FROM docker.io/library/golang:1.26.1-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app ./cmd/app

FROM docker.io/library/alpine:3.23 AS runtime
RUN apk add --no-cache ca-certificates \
    && addgroup -g 10001 app \
    && adduser -D -H -u 10001 -G app app \
    && mkdir -p /data \
    && chown app:app /data \
    && chmod 750 /data
COPY --from=builder /out/app /usr/local/bin/app
USER 10001:10001
WORKDIR /data
ENV HTTP_ADDR=:8080 DATABASE_PATH=/data/app.db LOG_LEVEL=info
EXPOSE 8080
ENTRYPOINT ["app"]
