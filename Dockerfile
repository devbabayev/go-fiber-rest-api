FROM golang:1.26.11-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN go build -o server .

FROM alpine:latest AS runtime

WORKDIR /app

COPY --from=builder /app/server .

EXPOSE 3000

CMD ["./server"]