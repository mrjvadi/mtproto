FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod .
COPY main.go .
RUN go build -ldflags="-s -w" -o panel .

FROM alpine:3.19
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /app/panel .
COPY templates/ templates/
COPY static/ static/
EXPOSE 8080
ENV LISTEN_ADDR=:8080
CMD ["./panel"]
