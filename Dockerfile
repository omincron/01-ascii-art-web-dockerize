# Stage 1: Build the Go binary
FROM golang:1.22 AS builder

# Set the working directory inside the container
WORKDIR /app

# Copy go.mod and go.sum and download dependencies
COPY go.mod ./
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -o ascii-art-web-dockerize .
# Stage 2: Create a smaller image with only the binary
FROM alpine:3.18

# Set the working directory in the container
WORKDIR /root/

# Copy the built binary from the builder stage
COPY --from=builder /app/ascii-art-web-dockerize .

# Copy the templates folder to ensure it's available at runtime
COPY --from=builder /app/templates ./templates

# Copy the banners folder to ensure it's available at runtime
COPY --from=builder /app/banners ./banners

# Set environment variables, if any, here
# ENV EXAMPLE_ENV_VAR=example_value

# Expose the port that your Go server listens on
EXPOSE 8080

# Command to run the binary
CMD ["./ascii-art-web-dockerize"]
