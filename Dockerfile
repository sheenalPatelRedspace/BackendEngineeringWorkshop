# Use the official Go image as the base image to build our application
FROM golang:1.27.4 AS builder

# Set the working directory inside the Docker container
WORKDIR /app

# Copy the Go module file into the container
COPY go.mod ./

# Copy the Chapter 1 Go source code into the container
COPY ch1-wikipedia/ ./ch1-wikipedia/

# Build the Go application and create an executable named wiki-stat
RUN go build -o wiki-stat ./ch1-wikipedia

# Run the application when the container starts
CMD ["/app/wiki-stat"]