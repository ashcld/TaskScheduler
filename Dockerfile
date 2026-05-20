FROM golang:1.25-alpine AS builder

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o scheduler ./cmd/scheduler/main.go

FROM ubuntu:latest

WORKDIR /app

COPY --from=builder /build/scheduler .
COPY --from=builder /build/web ./web

ENV TODO_PORT=7540
ENV TODO_DBPATH=/app/scheduler.db
ENV TODO_PASSWORD=

EXPOSE 7540

CMD ["./scheduler"]