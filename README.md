# Feed API

A RESTful social feed API built with Go, Gin, PostgreSQL, and GORM. Supports passwordless authentication via OTP email, posts, and comments.

## Tech Stack

- **Language:** Go
- **Framework:** [Gin](https://github.com/gin-gonic/gin)
- **Database:** PostgreSQL (via [pgx](https://github.com/jackc/pgx) + [GORM](https://gorm.io))
- **Auth:** JWT + OTP (email-based, passwordless)
- **Migrations:** [golang-migrate](https://github.com/golang-migrate/migrate)
- **Mailer:** [gomail](https://github.com/go-gomail/gomail)

## Project Structure

```
.
├── api/            # Router setup and health check
├── bootstrap/      # App wiring (config, DB, mailer)
├── config/         # Env var helpers
├── database/       # DB connection and migrations
├── internal/
│   ├── handler/    # HTTP handlers (auth, posts, comments, users)
│   ├── mailer/     # Email sending
│   ├── service/    # Business logic
│   └── store/      # Data access layer
```

## Prerequisites

- Go 1.21+
- Docker & Docker Compose
- [golang-migrate CLI](https://github.com/golang-migrate/migrate/tree/master/cmd/migrate)

## Getting Started

### 1. Start the database

```bash
docker-compose up -d
```

### 2. Configure environment

Create a `.envrc` file in the project root (used by Makefile and the app):

```bash
export ADDR=:8080
export DB_ADDR=postgres://root:password@localhost:5433/feed?sslmode=disable
export DB_MIGRATOR_ADDR=postgres://root:password@localhost:5433/feed?sslmode=disable

# Mailer config
export SMTP_HOST=smtp.example.com
export SMTP_PORT=587
export SMTP_USERNAME=your@email.com
export SMTP_PASSWORD=yourpassword
export SMTP_FROM=your@email.com
```

### 3. Run migrations

```bash
make migrate-up
```

### 4. Run the server

```bash
go run ./bootstrap
```

The server starts on `:8080` by default.

## API Endpoints

All routes are prefixed with `/v1`.

### Health

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/v1/health` | No | Health check |

### Auth

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/v1/auth/request-otp` | No | Send OTP to email |
| POST | `/v1/auth/verify-otp` | No | Verify OTP and get JWT |

**Request OTP:**
```json
{ "username": "user@example.com" }
```

**Verify OTP:**
```json
{ "username": "user@example.com", "code": "123456" }
```

Returns: `{ "token": "<jwt>" }`

### Posts (requires JWT)

Pass `Authorization: Bearer <token>` header on protected routes.

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/v1/posts/` | Yes | Create a post |
| GET | `/v1/posts/:post_id` | Yes | Get post by ID |
| GET | `/v1/posts/user/:user_id` | Yes | Get posts by user |
| PUT | `/v1/posts/:post_id` | Yes | Update own post |
| DELETE | `/v1/posts/:post_id` | Yes | Delete own post |

**Create/Update post body:**
```json
{ "title": "Hello", "content": "World" }
```

Listing endpoints support `?page=1&page_size=10` query params.

### Comments (requires JWT)

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/v1/comments/posts/:post_id/comments/` | Yes | Add a comment |
| GET | `/v1/comments/posts/:post_id/comments/` | Yes | Get comments for a post |

**Comment body:**
```json
{ "content": "Nice post!" }
```

### Users

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/v1/users/me` | Yes | Get current user profile |
| GET | `/v1/users/:username` | No | Get user by username |

## Database Migrations

```bash
# Create a new migration
make migrate-create name=<migration_name>

# Apply all pending migrations
make migrate-up

# Roll back N steps
make migrate-down N
```

## Postman

A Postman collection and environment are included:

- `feed.postman_collection.json`
- `feed.postman_environment.json`

Import both into Postman to test the API interactively.
