# Build stage
FROM golang:1.24.5 AS builder
WORKDIR /app
# Salin dependency dan download modul
COPY go.mod go.sum ./
RUN go mod download
# Salin source code
COPY . .
# Jalankan aplikasi
RUN CGO_ENABLED=0 GOOS=linux go build -o main .

# Final stage
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/main .

EXPOSE 8000

# Jalankan aplikasi
CMD ["./main"]