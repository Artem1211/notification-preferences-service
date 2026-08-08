FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /app/bin/server .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates \
    && addgroup -S app && adduser -S app -G app
COPY --from=migrate/migrate:v4.17.1 /usr/local/bin/migrate /usr/local/bin/migrate
WORKDIR /app
COPY --from=builder --chown=app:app /app/bin/server ./server
COPY --chown=app:app migrations ./migrations
USER app
EXPOSE 3000
CMD ["sh", "-c", "migrate -path migrations -database \"$DATABASE_URL\" up && ./server"]
