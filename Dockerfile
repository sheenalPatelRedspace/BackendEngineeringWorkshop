# Step 1: Build the application 

# Use the official Go image as the base image to build our application
FROM golang:1.27.4 AS builder

# Set the working directory inside the Docker container
WORKDIR /app

# Copy the Go module file into the container
COPY go.mod ./

# Copy the Chapter 1 Go source code into the container
COPY ch1-wikipedia/ ./ch1-wikipedia/

# Build the Go application and create an executable named wiki-stat
# CGO_ENABLED=0 tells Go to build a fully self-contained program
RUN CGO_ENABLED=0 go build -o wiki-stat ./ch1-wikipedia



# Step 2: Multi-stage build

# Start a new, empty image without Go or other extra tools
FROM scratch

# Copy the compiled Go executable from the builder stage
COPY --from=builder /app/wiki-stat /app/wiki-stat

# Copy SSL certificates from the builder stage so the application can make secure HTTPS connections
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy config file
COPY --from=builder /app/ch1-wikipedia/config.json /ch1-wikipedia/config.json

# Run the application when the container starts
CMD ["/app/wiki-stat", "-config=/ch1-wikipedia/config.json"]