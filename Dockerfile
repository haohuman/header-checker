FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY go.mod ./
COPY main.go ./
RUN go build -o header-checker .

FROM alpine:3.20
WORKDIR /app
COPY --from=builder /app/header-checker /app/header-checker
EXPOSE 8080
ENTRYPOINT ["/app/header-checker"]
