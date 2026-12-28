# Stage 1: Build the Go binary
FROM golang:1.27-alpine AS build
WORKDIR /app

# Copy go.mod and go.sum first for better layer caching
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code and build
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o server .

# Stage 2: Run the binary
FROM alpine:latest
WORKDIR /app

# Copy CA certificates (needed if your backend makes HTTPS calls)
RUN apk --no-cache add ca-certificates

COPY --from=build /app/server .

# Change 8080 if your Gin server listens on a different port
EXPOSE 8080
CMD ["./server"]