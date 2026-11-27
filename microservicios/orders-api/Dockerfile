# ---------- Etapa 1: compilar ----------
FROM golang:1.22-alpine AS build
WORKDIR /src

COPY go.mod go.sum* ./
COPY *.go ./

# `go mod tidy` resuelve dependencias y genera go.sum si aún no existe
RUN go mod tidy && CGO_ENABLED=0 go build -o /orders-api .

# ---------- Etapa 2: imagen final liviana ----------
FROM alpine:3.20
RUN adduser -D app && mkdir /data && chown app:app /data
COPY --from=build /orders-api /usr/local/bin/orders-api
USER app

ENV DB_PATH=/data/orders.db
EXPOSE 8002

CMD ["orders-api"]
