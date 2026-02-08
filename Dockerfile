FROM golang:1.25.1-alpine AS builder

WORKDIR /app

COPY go.mod go.sum* ./

RUN go mod download || true

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o producer .

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/producer .

EXPOSE 8080

CMD ["./producer"]
