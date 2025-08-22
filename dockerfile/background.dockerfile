#build
FROM golang:1.24-alpine AS builder

WORKDIR /app

ENV CGO_ENABLED=0 \
    GOOS=linux

COPY go.mod go.sum ./

RUN go mod download

COPY . ./

RUN go build -o background ./cmd/background

#run
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/background ./
COPY ./cmd/background/background.env ./

EXPOSE 8081

CMD ["./background"]