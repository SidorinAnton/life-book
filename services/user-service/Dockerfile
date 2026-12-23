FROM golang:1.26-alpine AS builder
WORKDIR /src
ENV GOWORK=off CGO_ENABLED=0 GOOS=linux
RUN apk add --no-cache git ca-certificates
COPY services/user-service/go.mod services/user-service/go.sum* ./services/user-service/
WORKDIR /src/services/user-service
RUN go mod download
COPY services/user-service/ ./
RUN go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/api/v1 && \
    go build -trimpath -ldflags="-s -w" -o /out/worker ./cmd/worker && \
    go build -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate

FROM alpine:3
WORKDIR /app
RUN apk add --no-cache ca-certificates wget
COPY --from=builder /out/server ./server
COPY --from=builder /out/worker ./worker
COPY --from=builder /out/migrate ./migrate
COPY --from=builder /src/services/user-service/migrations ./migrations
EXPOSE 8081 50051
CMD ["./server"]
