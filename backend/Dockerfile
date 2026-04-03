# Step 1: Build stage
FROM golang:1.26-alpine AS builder

WORKDIR /app

# Copy dependency files first (better caching)
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the application
RUN go build -o main ./cmd/api/main.go


# Step 2: Run stage
FROM alpine:latest
WORKDIR /app

# Copy only the compiled binary from the builder
COPY --from=builder /app/main .
# Copy .env if you are using one
COPY .env . 

EXPOSE 8080

CMD ["./main"]