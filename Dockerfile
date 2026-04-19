FROM golang:1.25.3-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /out/aid-accounting-system ./cmd/server

FROM alpine:3.22

WORKDIR /app

RUN addgroup -S app && adduser -S app -G app

COPY --from=builder /out/aid-accounting-system /app/aid-accounting-system
COPY --from=builder /app/web /app/web
COPY --from=builder /app/db /app/db

RUN mkdir -p /app/storage/uploads/shipments && chown -R app:app /app

USER app

EXPOSE 8080

ENTRYPOINT ["/app/aid-accounting-system"]
