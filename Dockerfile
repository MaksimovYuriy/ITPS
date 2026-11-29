FROM golang:1.26 AS build
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o /app/bin/api ./cmd/api

FROM debian:trixie-slim
WORKDIR /app

COPY --from=build /app/bin/api ./itps-api
EXPOSE 8080
CMD ["./itps-api"]