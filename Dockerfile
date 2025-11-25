# использую одноэтапную сборку, т.к. для тестирования так быстрее. В будущем поменяю на двухэтапную.
FROM golang:1.25.1-alpine

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN go build -o main "./cmd/app"

CMD ["./main"]
