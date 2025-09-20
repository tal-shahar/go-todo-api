# Go Todo API

A well-structured RESTful API for managing todo items built with Go 1.22+.

## Features

- ✅ CRUD operations for todos
- ✅ Health check endpoint
- ✅ Structured codebase with separation of concerns
- ✅ Middleware for logging
- ✅ Configuration management
- ✅ Graceful shutdown
- ✅ Docker support

## Project Structure

```
├── config/          # Configuration management
├── docs/            # API documentation
├── handlers/        # HTTP request handlers
├── middleware/      # HTTP middleware
├── models/          # Data models and DTOs
├── routes/          # Route definitions
├── store/           # Data storage layer
├── main.go          # Application entry point
├── Dockerfile       # Container configuration
├── docker-compose.yml
└── Makefile         # Build automation
```

## Quick Start

### Using Go
```powershell
# Install dependencies
go mod tidy

# Run the application
go run main.go

# Or build and run
go build -o bin/todo-api
.\bin\todo-api.exe
```

### Using Docker
```powershell
# Build and run with Docker Compose
docker-compose up --build

# Or build and run with Docker
docker build -t go-todo-api .
docker run -p 8080:8080 go-todo-api
```

### Using Make
```powershell
# Build the application
make build

# Run the application
make run

# Run tests
make test

# Build Docker image
make docker-build
```

## API Endpoints

- `GET /health` - Health check
- `GET /todos` - Get all todos
- `GET /todos/{id}` - Get todo by ID
- `POST /todos` - Create new todo
- `PUT /todos/{id}` - Update todo
- `DELETE /todos/{id}` - Delete todo

See [API Documentation](docs/API.md) for detailed examples.

## Configuration

Configure the application using environment variables:

```powershell
$env:PORT=8080
$env:READ_TIMEOUT=5
$env:WRITE_TIMEOUT=10
$env:IDLE_TIMEOUT=60
```

## Development

The codebase follows clean architecture principles:

- **Models**: Data structures and validation
- **Handlers**: HTTP request/response handling
- **Store**: Data persistence layer
- **Middleware**: Cross-cutting concerns
- **Routes**: URL routing configuration
- **Config**: Application configuration

## Testing

```powershell
# Run tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific package tests
go test ./handlers/
```

## Example Usage

### Create a Todo
```powershell
Invoke-RestMethod -Uri "http://localhost:8080/todos" -Method POST -ContentType "application/json" -Body '{"title": "Learn Go programming"}'
```

### Get All Todos
```powershell
Invoke-RestMethod -Uri "http://localhost:8080/todos" -Method GET
```

### Update a Todo
```powershell
Invoke-RestMethod -Uri "http://localhost:8080/todos/1" -Method PUT -ContentType "application/json" -Body '{"title": "Master Go programming", "done": true}'
```

### Delete a Todo
```powershell
Invoke-RestMethod -Uri "http://localhost:8080/todos/1" -Method DELETE
```

## License

MIT License
