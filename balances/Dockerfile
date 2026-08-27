FROM golang:1.26

WORKDIR /app/

RUN apt-get update && apt-get install -y librdkafka-dev

CMD go run ./cmd/main.go