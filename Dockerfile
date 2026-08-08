FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /app/bin/server .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=migrate/migrate:v4.17.1 /usr/local/bin/migrate /usr/local/bin/migrate
WORKDIR /app
COPY --from=builder /app/bin/server ./server
COPY migrations ./migrations
EXPOSE 3000
CMD ["sh", "-c", "migrate -path migrations -database \"$DATABASE_URL\" up && ./server"]
