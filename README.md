# Blog Platform API

A `REST`ful blog platform API built with Go, featuring user authentication, post management, comments, and scheduled publishing.

## Features

- User registration and authentication with JWT
- CRUD operations for blog posts
- Comment system
- Scheduled post publishing with worker pool
- PostgreSQL database with proper indexing
- Clean architecture (Handler → Service → Repository)
- Request logging and error handling
- Graceful shutdown
- Docker support

## Technology Stack

- **Language**: Go 1.22+
- **Database**: PostgreSQL 15
- **Router**: chi v5
- **ORM/Query Builder**: sqlx
- **Authentication**: JWT (golang-jwt/jwt)
- **Password Hashing**: bcrypt
- **Containerization**: Docker & Docker Compose

## Prerequisites

- Go 1.22 or higher
- Docker and Docker Compose
- PostgreSQL 15 (or use Docker)

## Installation

### Local Development

- Clone the repository:
```bash
git clone <repository-url>
cd blog-platform
```

- Copy environment variables:
```bash
cp .env.example .env
```

- Start PostgreSQL:
```bash
docker compose up -d postgres
```

- Run the application:
```bash
go run cmd/api/main.go
```

- Using Docker Compose run the entire stack with one command:
```bash
docker-compose up -d
```

---

API Documentation

Health Check
GET /api/health - Check service health

Authentication
POST /api/register - Register new user
POST /api/login - Login and get JWT token

Posts
GET /api/posts - Get all published posts (public)
GET /api/posts/{id} - Get single post (public)
POST /api/posts - Create new post (authenticated)
PUT /api/posts/{id} - Update post (author only)
DELETE /api/posts/{id} - Delete post (author only)

Comments
GET /api/posts/{postId}/comments - Get comments for a post (public)
POST /api/posts/{postId}/comments - Add comment to a post (authenticated)

---

Example Requests

Register User
```bash
curl -X POST http://localhost:8080/api/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123"}'
```

Login
```bash
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123"}'
```

Create Post (with immediate publish)
```bash
curl -X POST http://localhost:8080/api/posts \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-token>" \
  -d '{"title":"My First Post","content":"This is my first blog post!"}'
```

Create Post (scheduled Zulu/UTC+0 publish)
```bash
curl -X POST http://localhost:8080/api/posts \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-token>" \
  -d '{"title":"Scheduled Post","content":"This will be published later","publish_at":"2024-12-31T12:00:00Z"}'
```

Get Posts with Pagination
```bash
curl "http://localhost:8080/api/posts?limit=10&offset=0"
```

Add Comment
```bash
curl -X POST http://localhost:8080/api/posts/1/comments \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-token>" \
  -d '{"content":"Great post!"}'
```

---

Database Schema

Users Table
id (bigint, primary key)
email (varchar, unique)
password (varchar)
created_at (timestamp)
updated_at (timestamp)

Posts Table
id (bigint, primary key)
title (varchar)
content (text)
user_id (bigint, foreign key)
status (varchar: draft/published)
publish_at (timestamp)
created_at (timestamp)
updated_at (timestamp)

Comments Table
id (bigint, primary key)
content (text)
user_id (bigint, foreign key)
post_id (bigint, foreign key)
created_at (timestamp)

---

## Testing

The project includes basic, race and coverage tests.

---

Project Structure
```text
.
├── cmd/
│   └── api/               # Application entry point
├── internal/
│   ├── config/            # Configuration management
│   ├── models/            # Data models and DTOs
│   ├── repository/        # Database operations with tests
│   ├── service/           # Business logic with tests
│   ├── handler/           # HTTP handlers
│   ├── middleware/        # HTTP middleware
│   └── scheduler/         # Background job scheduler
├── migrations/            # Database migrations
├── docker-compose.yml     # Docker Compose configuration
├── Dockerfile             # Docker build configuration
├── .env.example           # Environment variables example
└── README.md              # Project documentation
└── Makefile               # Makefile for deploy and tests
```

---

Configuration

Environment variables:

Variable	Description	Default
DB_HOST	PostgreSQL host	localhost
DB_PORT	PostgreSQL port	5432
DB_USER	PostgreSQL user	postgres
DB_PASSWORD	PostgreSQL password	postgres
DB_NAME	Database name	blog_platform
SERVER_PORT	API server port	8080
JWT_SECRET	JWT signing secret	your-secret-key
JWT_EXPIRY_HOURS	Token expiry in hours	24
SCHEDULER_INTERVAL_SECONDS	Publisher interval	10
WORKER_COUNT	Number of publisher workers	5

---

Features

Scheduled Publishing
Posts with future publish_at are created as drafts

Scheduler checks every N seconds for posts ready to publish

Worker pool processes publications concurrently

Graceful shutdown ensures in-progress publications complete

Authentication

Passwords hashed with bcrypt

JWT tokens for stateless authentication

Token validation middleware for protected routes

Error Handling
Centralized error handling

Consistent JSON error responses

Proper HTTP status codes

Logging
Request logging with method, path, status, and duration

Scheduler activity logging

Error logging with context

---

License
MIT