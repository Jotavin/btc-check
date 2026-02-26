# -------- Stage 1: Build --------
FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o price-monitor

# -------- Stage 2: Runtime --------
FROM alpine:latest

WORKDIR /app

RUN apk --no-cache add ca-certificates

COPY --from=builder /app/price-monitor .

EXPOSE 3000

CMD ["./price-monitor"]