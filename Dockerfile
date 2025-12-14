# Build stage - compile the Go application
FROM alpine:latest AS builder

# Install Go
RUN apk add --no-cache go

# Set the working directory
WORKDIR /src

# Copy source code
COPY go.mod .
COPY main.go .

# Build the application
RUN go build -o /app/docker-lab-storage main.go

# Development stage - for development with bind mounts
FROM alpine:latest AS development

# Install Go and other build tools
RUN apk add --no-cache go

RUN mkdir /app

# Set the working directory
WORKDIR /src

# Default command to keep container running
CMD ["/bin/sh"]

# Production stage - minimal image with just the binary
FROM alpine:latest AS production

# Copy the compiled binary from builder stage
COPY --from=builder /app/docker-lab-storage /app/docker-lab-storage

# Expose the HTTP server port
EXPOSE 8080

# Run the application
CMD ["/app/docker-lab-storage"]
