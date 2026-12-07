FROM golang:1.26-alpine AS builder

WORKDIR /src

ENV GOWORK=off \
    CGO_ENABLED=0 \
    GOOS=linux

RUN apk add --no-cache git ca-certificates

COPY services/gateway/go.mod services/gateway/go.sum* ./services/gateway/

WORKDIR /src/services/gateway
RUN go mod download

COPY services/gateway/ ./

RUN go build -trimpath -ldflags="-s -w" -o /out/gateway ./cmd/api

FROM alpine:3

WORKDIR /app

RUN apk add --no-cache ca-certificates wget

COPY --from=builder /out/gateway ./gateway

EXPOSE 8080

CMD ["./gateway"]