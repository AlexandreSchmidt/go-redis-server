FROM golang:1.24-alpine

WORKDIR /app

COPY go.mod ./

COPY . .

RUN go build -o redis-server .

RUN mkdir -p /app/data

VOLUME ["/app/data"]

ENV ENV=PRD

EXPOSE 6379

CMD ["./redis-server"]
