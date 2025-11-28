FROM golang:1.25.1-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN GOOS=linux go build -o cli ./cmd/cli
RUN GOOS=linux go build -o worker ./cmd/worker


FROM alpine:3.20

WORKDIR /root/
COPY --from=builder ./app/cli .
COPY --from=builder ./app/worker .
COPY --from=builder ./app/.env .

CMD ["./cli", "--workers=3", "--path=./worker"]
