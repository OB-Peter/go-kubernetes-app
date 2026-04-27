FROM golang:1.23-alpine AS builder

WORKDIR /app

# enable reliable module downloads
ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOPROXY=https://proxy.golang.org,direct

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o main .

# small runtime image
FROM alpine:latest

WORKDIR /app


COPY --from=builder /app/main .

COPY --from=builder /app/static ./static

EXPOSE 80

CMD ["./main"]