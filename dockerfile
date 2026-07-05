FROM golang:1.26

# set wotrking directory
WORKDIR /go/src/app

# Copy the source code
COPY . .

# EXPLOSE the port
EXPOSE 8000

# Build the Go app
RUN go build -o main cmd/main.go

# Run the executable
CMD ["./main"]

