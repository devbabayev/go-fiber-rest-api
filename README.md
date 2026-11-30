# Go Fiber REST API

A simple RESTful API built with **Go, Fiber, GORM, and SQLite** to manage Todo items.

The project covers the fundamentals of backend API development, including HTTP methods, JSON handling, database operations, request validation, and error handling.

## Features

- Create, retrieve, and list Todo items
- Update existing Todo items
- Delete Todo items
- JSON request and response handling
- HTTP status codes and custom error responses
- Request validation
- SQLite database integration with GORM
- Docker containerization with multi-stage builds
- Persistent database storage using Docker Volumes

## Tech Stack

- **Language:** Go
- **Framework:** Fiber
- **ORM:** GORM
- **Database:** SQLite
- **Validation:** Go Playground Validator
- **API Testing:** Postman
- **Containerization:** Docker
- **Orchestration:** Docker Compose

## Getting Started

### Prerequisites

- Go installed on your machine
- Docker Desktop (for Docker setup)

### Installation

```bash
git clone <repository-url>
cd <project-directory>
go mod download
```

### Run Locally

```bash
go run .
```

## Run with Docker

Build and start the application:

```bash
docker compose up -d --build
```

Stop the application:

```bash
docker compose down
```

View application logs:

```bash
docker compose logs -f
```

The application uses Docker Compose to manage the container and a persistent Docker Volume for SQLite database storage.

## API Operations

| Method | Operation |
|---|---|
| GET | Retrieve all todos |
| GET | Retrieve a todo by ID |
| POST | Create a new todo |
| PUT | Update a todo |
| DELETE | Delete a todo |

## References

This project uses the following open-source libraries:

- [Go Fiber](https://github.com/gofiber/fiber)
- [GORM](https://github.com/go-gorm/gorm)
- [glebarez/sqlite](https://github.com/glebarez/sqlite)
- [Go Playground Validator](https://github.com/go-playground/validator)

---

**Author:** Nurlan Babayev

[GitHub](https://github.com/devbabayev)