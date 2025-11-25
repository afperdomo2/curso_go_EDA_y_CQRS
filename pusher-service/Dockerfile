ARG GO_VERSION=1.24.3
FROM golang:${GO_VERSION}-alpine AS builder

RUN go env -w GOPROXY=https://proxy.golang.org,direct
RUN apk add --no-cache git ca-certificates && update-ca-certificates

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY database/ ./database/
COPY events/ ./events/
COPY models/ ./models/
COPY repository/ ./repository/
COPY search/ ./search/

COPY pusher-service/ ./pusher-service/

RUN go build -o pusher-service ./pusher-service

FROM alpine:latest
WORKDIR /usr/bin
COPY --from=builder /app/pusher-service .
CMD ["./pusher-service"]