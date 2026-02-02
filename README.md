# Go Backend Template

A production-ready Go backend template featuring:

- **Gin** web framework
- **Hybrid Authentication** (Email/Password + Google OAuth)
- **PostgreSQL** database with **sqlc** for type-safe queries
- **JWT** token-based authentication
- **Structured logging** with zerolog
- **Webhook receiver** system with signature verification
- **Middleware stack** (CORS, rate limiting, request logging, recovery)

## Features

### Authentication
- Traditional email/password registration and login
- Google OAuth integration
- Automatic account linking (OAuth + password for same email)
- JWT token generation and validation
- Token refresh endpoint

### Database
- PostgreSQL with connection pooling
- Type-safe queries using sqlc
- Schema migrations support
- Hybrid user model supporting multiple auth methods

### Logging
- Structured JSON logging in production
- Pretty console logging in development
- Request ID tracking
- Context-aware logging

### Webhooks
- Generic webhook receiver endpoint
- Signature verification (HMAC-SHA256)
- Support for multiple sources (GitHub, Stripe, Slack, etc.)
- Async event processing
- Webhook storage for audit/replay

### Middleware
- CORS with configurable origins
- Rate limiting per IP
- Request/response logging
- Panic recovery with error tracking

## Project Structure

```
.
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── api/
│   │   ├── handlers/            # HTTP handlers
│   │   ├── middleware/          # Custom middleware
│   │   └── router.go            # Router setup
│   ├── auth/
│   │   ├── jwt.go              # JWT service
│   │   └── oauth.go            # OAuth service
│   ├── config/
│   │   └── config.go           # Configuration
│   ├── database/
│   │   └── db.go               # Database connection
│   ├── models/                  # sqlc generated code
│   └── webhooks/
│       ├── handler.go          # Webhook processor
│       └── validator.go        # Signature validation
├── pkg/
│   ├── logger/
│   │   └── logger.go           # Logging setup
│   └── response/
│       └── response.go         # API response helpers
├── sql/
│   ├── queries/                # sqlc query definitions
│   └── schema/                 # Database schema
├── .env.example
├── .gitignore
├── go.mod
├── go.sum
├── Makefile
├── README.md
└── sqlc.yaml
```

## Prerequisites

- Go 1.21 or later
- PostgreSQL 14 or later
- sqlc CLI (for code generation)

## Quick Start

### 1. Clone and Setup

```bash
# Clone the repository
git clone https://github.com/sabyabhoi/backend-template.git
cd backend-template

# Install dependencies
go mod download

# Install development tools (optional)
make install-tools
```

### 2. Configure Environment

```bash
# Copy example environment file
cp .env.example .env

# Edit .env with your configuration
# - Update database credentials
# - Set a secure JWT_SECRET
# - Configure Google OAuth (if using)
```

### 3. Setup Database

```bash
# Create PostgreSQL database
createdb backend_template

# Or using psql
psql -U postgres -c "CREATE DATABASE backend_template;"

# Apply schema migrations
psql -U postgres -d backend_template -f sql/schema/001_users.sql
psql -U postgres -d backend_template -f sql/schema/002_webhooks.sql
```

### 4. Generate sqlc Code

```bash
make sqlc
```

### 5. Run the Server

```bash
# Development
make run

# Or build and run
make build
./bin/server
```

The server will start at `http://localhost:8080`.

## API Endpoints

### Health Check

```
GET /health
```

### Authentication

```
POST /auth/register          # Register with email/password
POST /auth/login             # Login with email/password
POST /auth/refresh           # Refresh JWT token
GET  /auth/google/login      # Initiate Google OAuth
GET  /auth/google/callback   # Google OAuth callback
```

### Users (Protected)

```
GET    /api/v1/users/me              # Get current user profile
PUT    /api/v1/users/me              # Update profile
DELETE /api/v1/users/me              # Delete account
POST   /api/v1/users/me/link-google  # Link Google account
```

### Webhooks

```
POST /webhooks/:source       # Receive webhooks from any source
```

## Configuration

All configuration is done via environment variables. See `.env.example` for all available options.

| Variable | Description | Default |
|----------|-------------|---------|
| `SERVER_HOST` | Server bind host | `0.0.0.0` |
| `SERVER_PORT` | Server port | `8080` |
| `DB_HOST` | PostgreSQL host | `localhost` |
| `DB_PORT` | PostgreSQL port | `5432` |
| `DB_USER` | Database user | `postgres` |
| `DB_PASSWORD` | Database password | `postgres` |
| `DB_NAME` | Database name | `backend_template` |
| `JWT_SECRET` | JWT signing secret | - |
| `JWT_EXPIRATION` | Token expiration duration | `24h` |
| `GOOGLE_CLIENT_ID` | Google OAuth client ID | - |
| `GOOGLE_CLIENT_SECRET` | Google OAuth client secret | - |
| `GOOGLE_REDIRECT_URL` | OAuth callback URL | `http://localhost:8080/auth/google/callback` |
| `FRONTEND_URL` | Frontend URL for redirects | `http://localhost:3000` |
| `LOG_LEVEL` | Log level (debug, info, warn, error) | `info` |
| `RATE_LIMIT_RPS` | Requests per second limit | `10` |
| `CORS_ORIGINS` | Allowed CORS origins (comma-separated) | `http://localhost:3000` |

## Google OAuth Setup

1. Go to [Google Cloud Console](https://console.cloud.google.com)
2. Create a new project or select an existing one
3. Navigate to "APIs & Services" > "Credentials"
4. Click "Create Credentials" > "OAuth client ID"
5. Select "Web application"
6. Add authorized redirect URIs:
   - Development: `http://localhost:8080/auth/google/callback`
   - Production: `https://yourdomain.com/auth/google/callback`
7. Copy the Client ID and Client Secret to your `.env` file

## Usage Examples

### Register a New User

```bash
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "SecurePassword123!",
    "name": "John Doe"
  }'
```

### Login

```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "SecurePassword123!"
  }'
```

### Access Protected Endpoint

```bash
curl -X GET http://localhost:8080/api/v1/users/me \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

### Receive a Webhook

```bash
curl -X POST http://localhost:8080/webhooks/github \
  -H "Content-Type: application/json" \
  -H "X-Hub-Signature-256: sha256=..." \
  -H "X-GitHub-Event: push" \
  -d '{"ref": "refs/heads/main", ...}'
```

## Development

### Available Make Commands

```bash
make build          # Build the binary
make run            # Run the server
make test           # Run tests
make test-coverage  # Run tests with coverage
make sqlc           # Generate sqlc code
make fmt            # Format code
make lint           # Run linter
make clean          # Clean build files
make help           # Show all commands
```

### Adding New Endpoints

1. Create a new handler in `internal/api/handlers/`
2. Add routes in `internal/api/router.go`
3. Add necessary sqlc queries in `sql/queries/`
4. Run `make sqlc` to regenerate code

### Adding Webhook Handlers

```go
// Create a custom handler
type MyWebhookHandler struct {
    // ... dependencies
}

func (h *MyWebhookHandler) HandleEvent(ctx context.Context, event *webhooks.Event) error {
    // Process the event
    return nil
}

// Register it in main.go
processor.RegisterHandler("my-source", myHandler)
```

### Configuring Webhook Signature Verification

```go
// Register secrets for webhook sources
validator.RegisterSecret("github", "your-github-webhook-secret")
validator.RegisterSecret("stripe", "your-stripe-webhook-secret")
```

## Testing

```bash
# Run all tests
make test

# Run with coverage
make test-coverage

# Run specific package tests
go test -v ./internal/auth/...
```

## Production Deployment

### Environment Checklist

- [ ] Set a strong, unique `JWT_SECRET`
- [ ] Configure production database credentials
- [ ] Set `LOG_LEVEL=info` or `LOG_LEVEL=warn`
- [ ] Configure proper CORS origins
- [ ] Use HTTPS for OAuth redirects
- [ ] Set up database backups
- [ ] Configure monitoring/alerting

### Build for Production

```bash
# Build optimized binary
CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o bin/server ./cmd/server
```

## License

MIT License - feel free to use this template for your projects.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
