FROM golang:1.22.7

WORKDIR /app

COPY . .
RUN go mod download

RUN go build -o daca-api /app/cmd/api/main.go
RUN go build -o daca-jobs /app/cmd/cronjobs/main.go
