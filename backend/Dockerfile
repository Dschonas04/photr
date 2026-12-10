# Build stage
FROM golang:1.27.5-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags "-s -w" -o /server ./cmd/server

# Runtime stage
FROM alpine:3.25
RUN apk --no-cache add ca-certificates tzdata && adduser -D -H -u 10001 photr
COPY --from=builder /server /app/server
USER photr
EXPOSE 8080
HEALTHCHECK --interval=15s --timeout=3s --start-period=20s CMD wget -qO- http://127.0.0.1:8080/health >/dev/null || exit 1
CMD ["/app/server"]
