FROM golang:1.25.3-alpine3.22 AS builder
WORKDIR /app
COPY server.go .
RUN go build -o server server.go

FROM alpine:3.18
WORKDIR /root/
COPY --from=builder /app/server .
EXPOSE 8080
ENTRYPOINT ["./server"]
