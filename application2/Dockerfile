FROM golang:1.22-alpine
WORKDIR /app

# Copy your local Go source file into the container
COPY main.go .

# Build the Go binary
RUN go build -o mytool main.go

# Run the binary
CMD ["./mytool"]

