# Go Todo API Documentation

## Overview
A RESTful API for managing todo items built with Go 1.22+.

## API Endpoints

### Health Check
- **GET** `/health` - Returns the health status of the API

### Todo Management
- **GET** `/todos` - Get all todos
- **GET** `/todos/{id}` - Get a specific todo by ID
- **POST** `/todos` - Create a new todo
- **PUT** `/todos/{id}` - Update an existing todo
- **DELETE** `/todos/{id}` - Delete a todo

## Request/Response Examples

### Create Todo
```bash
POST /todos
Content-Type: application/json

{
  "title": "Learn Go programming"
}
```

Response:
```json
{
  "id": 1,
  "title": "Learn Go programming",
  "done": false,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

### Update Todo
```bash
PUT /todos/1
Content-Type: application/json

{
  "title": "Master Go programming",
  "done": true
}
```

### Get All Todos
```bash
GET /todos
```

Response:
```json
[
  {
    "id": 1,
    "title": "Master Go programming",
    "done": true,
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T11:00:00Z"
  }
]
```

## Configuration
The API can be configured using environment variables:

- `PORT` - Server port (default: 8080)
- `READ_TIMEOUT` - Read timeout in seconds (default: 5)
- `WRITE_TIMEOUT` - Write timeout in seconds (default: 10)
- `IDLE_TIMEOUT` - Idle timeout in seconds (default: 60)

## Error Responses
All error responses follow this format:
```json
{
  "error": "Bad Request",
  "message": "Title is required"
}
```
