FROM golang:1.25 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ENV GOTOOLCHAIN=local
RUN CGO_ENABLED=0 GOOS=linux go build -o socialcontact ./cmd/server/main.go ./cmd/server/wire_gen.go

FROM alpine:latest

WORKDIR /root/

COPY --from=builder /app/socialcontact .
COPY --from=builder /app/configs ./configs

EXPOSE 8000

CMD ["./socialcontact"]
