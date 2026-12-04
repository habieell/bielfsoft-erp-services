# syntax=docker/dockerfile:1
FROM golang:1.24-alpine AS builder
WORKDIR /app

RUN apk add --no-cache git ca-certificates
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/erp-server .

FROM alpine:3.21
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata wget && \
    adduser -D -u 10001 appuser

COPY --from=builder /app/erp-server /app/erp-server
COPY --from=builder /app/internal/mailer/templates /app/internal/mailer/templates
COPY --from=builder /app/db/migrations /app/db/migrations

USER appuser
EXPOSE 9001
ENV TZ=Asia/Jakarta
ENTRYPOINT ["/app/erp-server"]
