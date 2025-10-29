# Go REST API Demo

A simple REST API built with Go and Gorilla Mux.

## Prerequisites

- Go 1.23.5 or higher
- Git

## Getting Started

### 1. Clone the Repository

```bash
git clone <repository-url>
cd Demo-1
```

### 2. Install Dependencies

Run this command to download all required dependencies:

```bash
go mod download
```

Alternatively, Go will automatically download dependencies when you build or run the project.

### 3. Run the Application

```bash
go run main.go
```

The server will start on `http://localhost:8080`.

### 4. Test the API

Open your browser or use curl:

```bash
# Test the root endpoint
curl http://localhost:8080/

# Response: "Welcome to the Go REST API!"
```

## Project Structure

```
Demo-1/
├── cmd/           # Additional command files
├── main.go        # Main application entry point
├── go.mod         # Go module definition
├── go.sum         # Dependency checksums
└── README.md      # This file
```

## Dependencies

- **Gorilla Mux** (`v1.8.1`) - HTTP router and URL matcher

## Development

1. Make changes to `main.go` or other files
2. Run `go run main.go` to test your changes
3. Build the executable with `go build -o main main.go`
4. Execute it with `./main` (Linux/Mac) or `main.exe` (Windows)

## Contributing

1. Create a new branch
2. Make your changes
3. Test thoroughly
4. Submit a pull request

