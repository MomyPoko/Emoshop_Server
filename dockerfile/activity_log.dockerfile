# build
FROM golang:1.24-alpine AS builder

WORKDIR /app

ENV CGO_ENABLED=0 \
    GOOS=linux 

COPY go.mod go.sum ./

RUN go mod download

COPY . ./

RUN go build -o activitylog ./cmd/activitylog

# run
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/activitylog ./
COPY ./cmd/activitylog/activitylog.env ./

EXPOSE 8083

CMD ["./activitylog"]

