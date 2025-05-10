FROM golang:1.24.3

WORKDIR /app

ARG BUILD_HASH
ENV BUILD_HASH=$BUILD_HASH

COPY . .
RUN go mod download

RUN go build -o daca-api /app/cmd/api/main.go
RUN go build -o daca-jobs /app/cmd/cronjobs/main.go
