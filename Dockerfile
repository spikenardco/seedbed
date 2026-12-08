FROM golang:1.26.1-alpine AS builder

RUN apk add --no-cache ca-certificates

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN mkdir -p /out/data \
    && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app ./cmd/app

FROM scratch

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder --chown=10001:10001 /out/data /data
COPY --from=builder /out/app /app

USER 10001:10001
WORKDIR /data
ENV PORT=8080 DATABASE_PATH=/data/app.db
EXPOSE 8080
ENTRYPOINT ["/app"]
