# build
FROM golang:1.24-alpine AS builder

WORKDIR /app

ENV CGO_ENABLED=0 \
    GOOS=linux 

COPY go.mod go.sum ./

RUN go mod download

COPY . ./

RUN go build -o product_cart_order ./cmd/product_cart_order

# run
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/product_cart_order ./
COPY ./cmd/product_cart_order/product_cart_order.env ./

EXPOSE 8082

CMD ["./product_cart_order"]

