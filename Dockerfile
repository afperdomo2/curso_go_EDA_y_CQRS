# Define la versión de Go a usar en el build
ARG GO_VERSION=1.24.3

# Usa la imagen oficial de Go con Alpine Linux como base para el builder
FROM golang:${GO_VERSION}-alpine AS builder

# Configura el proxy de módulos de Go para descarga directa
RUN go env -w GOPROXY=direct
# Instala git y certificados CA necesarios para descargar dependencias
RUN apk add --no-cache git
RUN apk --no-cache add ca-certificates && update-ca-certificates

# Establece el directorio de trabajo dentro del contenedor
WORKDIR /src

# Copia los archivos de módulos de Go para aprovechar el cache de Docker
COPY ./go.mod ./go.sum ./
# Descarga las dependencias del proyecto
RUN go mod download

# Copia el código fuente del proyecto
COPY database database
COPY events events
COPY feed-service feed-service
COPY query-service query-service
COPY pusher-service pusher-service
COPY models models
COPY repository repository
COPY search search

# Compila e instala todos los binarios del proyecto
RUN go install ./...

# Usa Alpine Linux como imagen base para la imagen final (más ligera)
FROM alpine:latest
# Establece el directorio de trabajo en la imagen final
WORKDIR /usr/bin

# Copia los binarios compilados desde la etapa de builder
COPY --from=builder /go/bin .