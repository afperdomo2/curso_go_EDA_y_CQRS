ARG GO_VERSION=1.24.3
FROM golang:${GO_VERSION}-alpine AS builder

RUN go env -w GOPROXY=https://proxy.golang.org,direct
RUN apk add --no-cache git ca-certificates && update-ca-certificates

WORKDIR /app

# Copiar archivos de dependencias
COPY go.mod go.sum ./
RUN go mod download

# Copiar código fuente de paquetes compartidos
COPY database/ ./database/
COPY events/ ./events/
COPY models/ ./models/
COPY repository/ ./repository/
COPY search/ ./search/

# Copiar código del servicio
COPY feed-service/ ./feed-service/

# Compilar
RUN go build -o feed-service ./feed-service

FROM alpine:latest
WORKDIR /usr/bin
COPY --from=builder /app/feed-service .
CMD ["./feed-service"]