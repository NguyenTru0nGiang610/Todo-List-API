# Todo List REST API in Go

A clean, beginner-friendly Todo List REST API built with Go, Gin, MySQL, `database/sql`, raw SQL, JWT authentication, and bcrypt password hashing.

## What This Project Demonstrates

- RESTful API design with proper HTTP methods and status codes
- User registration and login
- Password hashing with bcrypt
- JWT authentication using `Authorization: Bearer <token>`
- Authorization rules so users can only access their own todos
- CRUD operations for todos
- MySQL schema design with foreign keys and indexes
- Raw SQL using Go's `database/sql`
- Pagination, filtering, and sorting
- Request validation
- Consistent JSON error responses
- Clean modular architecture without GORM or Docker

## Tech Stack

- Go
- Gin
- MySQL
- `database/sql`
- `go-sql-driver/mysql`
- `golang-jwt/jwt`
- `golang.org/x/crypto/bcrypt`
- `godotenv`

## Project Structure

```text
todo-api-go/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── config/
│   │   └── config.go
│   ├── database/
│   │   └── mysql.go
│   ├── models/
│   │   ├── user.go
│   │   └── todo.go
│   ├── repositories/
│   │   ├── user_repository.go
│   │   └── todo_repository.go
│   ├── services/
│   │   ├── auth_service.go
│   │   └── todo_service.go
│   ├── handlers/
│   │   ├── auth_handler.go
│   │   └── todo_handler.go
│   ├── middleware/
│   │   └── auth_middleware.go
│   ├── routes/
│   │   └── routes.go
│   └── utils/
│       ├── jwt.go
│       └── password.go
├── .env.example
├── go.mod
└── README.md
```

## Architecture

The API is split into focused layers:

- `cmd/api`: application entry point
- `config`: reads environment variables
- `database`: connects to MySQL and creates tables automatically
- `models`: Go structs representing users and todos
- `repositories`: raw SQL queries using `database/sql`
- `services`: business rules such as authentication, ownership checks, validation, pagination defaults
- `handlers`: HTTP request parsing and response mapping
- `middleware`: JWT authentication middleware
- `routes`: route registration
- `utils`: JWT and password helpers

## Database Schema

Tables are created automatically on startup if they do not exist.

### users

| Column | Type | Notes |
| --- | --- | --- |
| `id` | BIGINT UNSIGNED | Primary key, auto increment |
| `name` | VARCHAR(100) | Required |
| `email` | VARCHAR(255) | Required, unique |
| `password_hash` | VARCHAR(255) | Required |
| `created_at` | TIMESTAMP | Defaults to current timestamp |

### todos

| Column | Type | Notes |
| --- | --- | --- |
| `id` | BIGINT UNSIGNED | Primary key, auto increment |
| `user_id` | BIGINT UNSIGNED | Foreign key to `users.id` |
| `title` | VARCHAR(255) | Required |
| `description` | TEXT | Optional |
| `status` | ENUM | `pending` or `done` |
| `created_at` | TIMESTAMP | Defaults to current timestamp |
| `updated_at` | TIMESTAMP | Auto-updated on change |

## Authentication Flow

1. A user registers with name, email, and password.
2. The password is hashed using bcrypt before being stored.
3. The API returns a JWT token.
4. The client sends the token on protected requests:

```http
Authorization: Bearer <token>
```

5. The middleware validates the token and stores the authenticated user ID in the Gin context.

## Authorization Rules

Every todo belongs to one user through `todos.user_id`.

- A user can list only their own todos.
- A user can create todos only for themselves.
- A user can read, update, or delete only their own todos.
- If a todo does not exist, the API returns `404`.
- If a todo exists but belongs to another user, the API returns `403`.

## API Endpoints

### Public

| Method | Endpoint | Description |
| --- | --- | --- |
| POST | `/api/register` | Register a new user |
| POST | `/api/login` | Login and receive a JWT |

### Protected

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/api/todos` | List todos |
| POST | `/api/todos` | Create a todo |
| GET | `/api/todos/:id` | Get one todo |
| PUT | `/api/todos/:id` | Update one todo |
| DELETE | `/api/todos/:id` | Delete one todo |

## Pagination, Filtering, and Sorting

List todos with:

```http
GET /api/todos?page=1&limit=10&status=pending&sort=created_at_desc
```

Supported query parameters:

| Parameter | Default | Notes |
| --- | --- | --- |
| `page` | `1` | Values below 1 fall back to 1 |
| `limit` | `10` | Max value is 100 |
| `status` | none | Optional: `pending` or `done` |
| `sort` | `created_at_desc` | See supported values below |

Supported sort values:

- `created_at_desc`
- `created_at_asc`
- `updated_at_desc`
- `updated_at_asc`
- `title_asc`
- `title_desc`

## Error Responses

All errors use this JSON shape:

```json
{
  "message": "..."
}
```

Common status codes:

| Code | Meaning |
| --- | --- |
| `400` | Validation error |
| `401` | Missing, invalid, or expired token |
| `403` | Authenticated user does not own the resource |
| `404` | Resource not found |
| `409` | Email already exists |
| `500` | Internal server error |

## Run Locally

### 1. Clone or enter the project

```bash
cd todo-api-go
```

### 2. Create your `.env`

```bash
cp .env.example .env
```

Update the values for your local MySQL server:

```env
APP_PORT=8080
DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_mysql_password
DB_NAME=todo_api_go
JWT_SECRET=replace_this_with_a_long_random_secret
JWT_EXPIRES_IN_HOURS=24
```

### 3. Install dependencies

```bash
go mod tidy
```

### 4. Start MySQL

Make sure MySQL is running locally and your configured user can create databases and tables.

The app automatically creates:

- the configured database if it does not exist
- the `users` table
- the `todos` table

### 5. Run the API

```bash
go run ./cmd/api
```

The server starts at:

```text
http://localhost:8080
```

## Curl Examples

### Register

```bash
curl -X POST http://localhost:8080/api/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Jane Doe",
    "email": "jane@example.com",
    "password": "password123"
  }'
```

### Login

```bash
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "jane@example.com",
    "password": "password123"
  }'
```

Save the returned token:

```bash
TOKEN="paste_token_here"
```

### Create Todo

```bash
curl -X POST http://localhost:8080/api/todos \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "title": "Prepare backend internship portfolio",
    "description": "Polish REST API project and README",
    "status": "pending"
  }'
```

### List Todos

```bash
curl "http://localhost:8080/api/todos?page=1&limit=10&status=pending&sort=created_at_desc" \
  -H "Authorization: Bearer $TOKEN"
```

### Get Todo

```bash
curl http://localhost:8080/api/todos/1 \
  -H "Authorization: Bearer $TOKEN"
```

### Update Todo

```bash
curl -X PUT http://localhost:8080/api/todos/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "title": "Prepare backend internship portfolio",
    "description": "Add curl examples and architecture notes",
    "status": "done"
  }'
```

### Delete Todo

```bash
curl -X DELETE http://localhost:8080/api/todos/1 \
  -H "Authorization: Bearer $TOKEN"
```