FROM golang:1.23.2-bullseye AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod tidy

COPY . .

RUN go build -o server .

FROM debian:bullseye-slim

WORKDIR /app

COPY --from=builder /app /app

EXPOSE 8080

CMD ["./server"]
