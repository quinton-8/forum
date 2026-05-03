FROM golang:1.25.0-alpine AS builder

RUN apk add --no-cache gcc musl-dev make

WORKDIR /app

COPY go.mod go.sum* ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=1 GOOS=linux go build -o server cmd/forum/main.go

FROM alpine:latest

RUN apk add --no-cache tzdata sqlite

WORKDIR /app

COPY --from=builder /app/server .

COPY ui/ ui/

ENV BLUEPRINT_DB_URL=/app/forum.db
ENV PORT=8080

EXPOSE 8080

CMD ["./server"]