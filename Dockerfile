FROM golang:1.24 AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY migrations /app/migrations
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/server


FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/main .
COPY --from=builder /app/config.yaml .
COPY --from=builder /app/docs ./docs
RUN chmod +x ./main
EXPOSE 8080

CMD ["./main"]