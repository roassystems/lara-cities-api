# Stage 1: Compilación
FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o lara-cities-api ./cmd/lara-cities-api

# Stage 2: Imagen mínima de ejecución
FROM alpine:3.19

RUN addgroup -S appgroup && adduser -S appuser -G appgroup

WORKDIR /app

COPY --from=builder /app/lara-cities-api .

USER appuser

EXPOSE 8080

ENTRYPOINT ["./lara-cities-api"]
