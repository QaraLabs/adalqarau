FROM golang:1.22.7

WORKDIR /app

COPY . .
RUN go mod download

RUN go build -o main /app/cmd/api/main.go
