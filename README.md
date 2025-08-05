# Fast Auth Service

A high-performance authentication microservice built with Go, featuring JWT tokens, secure password hashing, and a clean architecture. Supports both PostgreSQL and SQLite databases.

## 🚀 Features

- **Fast Performance**: Optimized with connection pooling and database indexing
- **Secure Authentication**: JWT tokens with bcrypt password hashing
- **Database Support**: PostgreSQL and SQLite support
- **Clean Architecture**: Separation of concerns with handlers, services, and models
- **Environment Configuration**: Flexible configuration management
- **Comprehensive Logging**: Structured logging with custom middleware
- **Health Checks**: Built-in health and metrics endpoints
- **Docker Support**: Ready for containerized deployment
- **Development Tools**: Hot reload, linting, and testing support

## 📁 Project Structure

```
auth-service/
├── cmd/
│   └── main.go              # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go        # Configuration management
│   ├── database/
│   │   └── database.go      # Database initialization and setup
│   ├── handlers/
│   │   └── auth.go          # HTTP request handlers
│   ├── middleware/
│   │   └── middleware.go    # HTTP middleware (CORS, logging, recovery)
│   ├── models/
│   │   └── user.go          # Data models and validation
│   ├── services/
│   │   └── auth_service.go  # Business logic layer
│   ├── tests/
│   │   └── auth_test.go     # Comprehensive tests
│   └── utils/
│       └── response.go      # Common response utilities
├── build/                   # Build artifacts
├── Dockerfile              # Docker configuration
├── docker-compose.yml      # Docker Compose setup with PostgreSQL
├── go.mod                  # Go module dependencies
├── go.sum                  # Dependency checksums
├── Makefile                # Build and development commands
└── README.md              # This file
```

## 🛠️ Quick Start

### Prerequisites

- Go 1.21 or higher
- PostgreSQL (for production) or SQLite (for development)

### Local Development

1. **Clone and setup**:
   ```bash
   git clone <repository-url>
   cd auth-service
   make deps
   ```

2. **Run with SQLite (default)**:
   ```bash
   make run
   ```

3. **Run with PostgreSQL**:
   ```bash
   # Start PostgreSQL
   docker-compose up postgres -d
   
   # Set environment variables
   export DB_DRIVER=postgres
   export DB_HOST=localhost
   export DB_PORT=5432
   export DB_USER=postgres
   export DB_PASSWORD=password
   export DB_NAME=auth_service
   
   # Run the service
   make run
   ```

4. **Development with hot reload**:
   ```bash
   make dev
   ```

### Environment Variables

The service supports the following environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8081` | Server port |
| `HOST` | `0.0.0.0` | Server host |
| `DB_DRIVER` | `postgres` | Database driver (`postgres` or `sqlite3`) |
| `DB_HOST` | `localhost` | Database host (PostgreSQL only) |
| `DB_PORT` | `5432` | Database port (PostgreSQL only) |
| `DB_USER` | `postgres` | Database user (PostgreSQL only) |
| `DB_PASSWORD` | `password` | Database password (PostgreSQL only) |
| `DB_NAME` | `auth_service` | Database name |
| `DB_SSLMODE` | `disable` | SSL mode (PostgreSQL only) |
| `DB_MAX_CONNS` | `10` | Maximum database connections |
| `JWT_SECRET` | `your-secret-key-change-in-production` | JWT signing secret |
| `JWT_EXPIRY_HOURS` | `168` | JWT token expiry (7 days) |

### Database Configuration

#### PostgreSQL (Recommended for Production)

```bash
# Environment variables for PostgreSQL
export DB_DRIVER=postgres
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=your_password
export DB_NAME=auth_service
export DB_SSLMODE=disable
```

#### SQLite (Good for Development)

```bash
# Environment variables for SQLite
export DB_DRIVER=sqlite3
export DB_NAME=./auth.db
```

## 📡 API Endpoints

### Authentication

#### Register User
```http
POST /auth/register
Content-Type: application/json

{
  "username": "john_doe",
  "email": "john@example.com",
  "password": "securepassword123"
}
```

**Response**:
```json
{
  "success": true,
  "message": "User registered successfully",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 1,
      "username": "john_doe",
      "email": "john@example.com",
      "created_at": "2024-01-01T12:00:00Z"
    }
  }
}
```

#### Login User
```http
POST /auth/login
Content-Type: application/json

{
  "username": "john_doe",
  "password": "securepassword123"
}
```

**Response**:
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 1,
      "username": "john_doe",
      "email": "john@example.com",
      "created_at": "2024-01-01T12:00:00Z"
    }
  }
}
```

#### Validate Token
```http
POST /auth/validate
Content-Type: application/json

{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**Response**:
```json
{
  "success": true,
  "message": "Token validation completed",
  "data": {
    "valid": true,
    "user_id": 1
  }
}
```

### System Endpoints

#### Health Check
```http
GET /health
```

**Response**:
```json
{
  "service": "auth-service",
  "status": "ok",
  "version": "1.0.0"
}
```

#### Metrics
```http
GET /metrics
```

**Response**:
```json
{
  "service": "auth-service",
  "metrics": {
    "uptime": "running"
  }
}
```

## 🐳 Docker Deployment

### Build and Run with Docker Compose (PostgreSQL)

```bash
# Start all services (PostgreSQL + Auth Service)
docker-compose up -d

# View logs
docker-compose logs -f

# Stop services
docker-compose down
```

### Build and Run with Docker (Standalone)

```bash
# Build Docker image
make docker-build

# Run container with PostgreSQL environment
docker run -p 8081:8081 \
  -e DB_DRIVER=postgres \
  -e DB_HOST=your-postgres-host \
  -e DB_PORT=5432 \
  -e DB_USER=postgres \
  -e DB_PASSWORD=your_password \
  -e DB_NAME=auth_service \
  auth-service:latest
```

## 🧪 Testing

### Run Tests
```bash
make test
```

### Run Tests with Coverage
```bash
make test-coverage
```

### Performance Benchmarks
```bash
make bench
```

## 🔧 Development

### Code Quality

```bash
# Format code
make fmt

# Lint code
make lint

# Security checks
make security
```

### Database Management

The service automatically creates the database and tables on startup.

#### PostgreSQL Setup

1. **Install PostgreSQL**:
   ```bash
   # macOS
   brew install postgresql
   brew services start postgresql
   
   # Ubuntu/Debian
   sudo apt-get install postgresql postgresql-contrib
   sudo systemctl start postgresql
   ```

2. **Create Database**:
   ```bash
   sudo -u postgres psql
   CREATE DATABASE auth_service;
   CREATE USER auth_user WITH PASSWORD 'your_password';
   GRANT ALL PRIVILEGES ON DATABASE auth_service TO auth_user;
   \q
   ```

3. **Set Environment Variables**:
   ```bash
   export DB_DRIVER=postgres
   export DB_HOST=localhost
   export DB_PORT=5432
   export DB_USER=auth_user
   export DB_PASSWORD=your_password
   export DB_NAME=auth_service
   ```

#### SQLite Setup (Development)

The service will automatically create the SQLite database file (`auth.db`) in the project root.

### Hot Reload Development

For development with automatic reloading:

```bash
make dev
```

This requires `air` to be installed, which will be automatically installed if not present.

## 📊 Performance Optimizations

- **Connection Pooling**: Database connections are pooled for better performance
- **Database Indexing**: Indexes on username and email fields for fast lookups
- **Efficient Queries**: Optimized SQL queries with proper error handling
- **Memory Management**: Proper resource cleanup and connection management
- **Structured Logging**: Custom logging middleware for better observability

## 🔒 Security Features

- **Password Hashing**: Bcrypt with default cost for secure password storage
- **JWT Tokens**: Secure token-based authentication
- **Input Validation**: Comprehensive request validation with Gin binding
- **CORS Support**: Configurable CORS middleware
- **Error Handling**: Secure error responses without information leakage

## 🚀 Production Deployment

### Environment Setup

1. Set production environment variables:
   ```bash
   export JWT_SECRET="your-super-secure-production-secret"
   export DB_DRIVER="postgres"
   export DB_HOST="your-production-db-host"
   export DB_PORT="5432"
   export DB_USER="your-db-user"
   export DB_PASSWORD="your-secure-password"
   export DB_NAME="auth_service"
   export DB_SSLMODE="require"
   export PORT="8081"
   ```

2. Build for production:
   ```bash
   make build
   ```

3. Run the service:
   ```bash
   ./build/auth-service
   ```

### Monitoring

The service provides health check and metrics endpoints for monitoring:

- `/health` - Service health status
- `/metrics` - Basic service metrics

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Run tests: `make test`
5. Run linting: `make lint`
6. Submit a pull request

## 📝 License

This project is licensed under the MIT License.

## 🆘 Support

For issues and questions:

1. Check the [API Documentation](#api-endpoints)
2. Review the [Configuration](#environment-variables)
3. Check the [Health Endpoint](#health-check) for service status
4. Open an issue in the repository 