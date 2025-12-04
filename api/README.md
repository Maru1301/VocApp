# VocApp API Server

This is the backend API server for the Japanese Vocabulary Memorization App (VocApp).

## Technology Stack

- Go 1.21
- MongoDB

## Features

- RESTful API for managing dictionary entries (add, list, search, update, delete)
- User authentication and authorization (placeholder, uses hardcoded user ID for now)

## Project Structure

```
api/
├── cmd/
│   └── vocapp-server/  # Main application entry point
├── internal/
│   ├── data/           # Database interactions (MongoDB repository)
│   ├── handlers/       # HTTP handlers
│   └── platform/       # Cross-cutting concerns (logging, context, middleware)
└── pkg/
    └── dictionary/     # Domain-specific types and interfaces (e.g., DictionaryEntry, Repository)
```

## Getting Started

### Prerequisites

- Go 1.21+
- MongoDB instance running

### Running the server

1.  **Navigate to the API directory**:
    ```bash
    cd api
    ```

2.  **Install dependencies**:
    ```bash
    go mod tidy
    ```

3.  **Configure Environment**:
    - Set the `MONGODB_URI` environment variable to your MongoDB connection string.
      Example (for local MongoDB):
      ```bash
      export MONGODB_URI="mongodb://localhost:27017"
      ```

4.  **Run the server**:
    ```bash
    go run ./cmd/vocapp-server
    ```
    The server will start on `http://localhost:8080`.

## API Endpoints

See `specs/001-japanese-vocab-app/contracts/openapi.yaml` for detailed API specifications.

## Testing

To run API tests:

```bash
cd api
go test ./...
```
