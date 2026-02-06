FROM golang:1.25.4-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o consumer

FROM alpine:3.20

RUN apk add --no-cache tzdata

ENV TZ=Asia/Jakarta

WORKDIR /app

COPY --from=builder /app/consumer /app/consumer

ENTRYPOINT ["./consumer"]
