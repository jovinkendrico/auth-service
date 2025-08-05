# PostgreSQL Setup Guide

This guide will help you set up PostgreSQL for the auth service.

## 🐳 Option 1: Docker (Recommended for Development)

### Using Docker Compose

1. **Start PostgreSQL with Docker**:
   ```bash
   make postgres-setup
   ```

2. **Run the auth service with PostgreSQL**:
   ```bash
   make run-postgres
   ```

### Manual Docker Setup

1. **Start PostgreSQL container**:
   ```bash
   docker run --name postgres-auth \
     -e POSTGRES_DB=auth_service \
     -e POSTGRES_USER=postgres \
     -e POSTGRES_PASSWORD=password \
     -p 5432:5432 \
     -d postgres:15-alpine
   ```

2. **Set environment variables**:
   ```bash
   export DB_DRIVER=postgres
   export DB_HOST=localhost
   export DB_PORT=5432
   export DB_USER=postgres
   export DB_PASSWORD=password
   export DB_NAME=auth_service
   export DB_SSLMODE=disable
   ```

3. **Run the auth service**:
   ```bash
   make run
   ```

## 🖥️ Option 2: Local PostgreSQL Installation

### macOS

1. **Install PostgreSQL**:
   ```bash
   brew install postgresql
   brew services start postgresql
   ```

2. **Create database and user**:
   ```bash
   psql postgres
   CREATE DATABASE auth_service;
   CREATE USER auth_user WITH PASSWORD 'your_password';
   GRANT ALL PRIVILEGES ON DATABASE auth_service TO auth_user;
   \q
   ```

3. **Set environment variables**:
   ```bash
   export DB_DRIVER=postgres
   export DB_HOST=localhost
   export DB_PORT=5432
   export DB_USER=auth_user
   export DB_PASSWORD=your_password
   export DB_NAME=auth_service
   export DB_SSLMODE=disable
   ```

### Ubuntu/Debian

1. **Install PostgreSQL**:
   ```bash
   sudo apt-get update
   sudo apt-get install postgresql postgresql-contrib
   sudo systemctl start postgresql
   sudo systemctl enable postgresql
   ```

2. **Create database and user**:
   ```bash
   sudo -u postgres psql
   CREATE DATABASE auth_service;
   CREATE USER auth_user WITH PASSWORD 'your_password';
   GRANT ALL PRIVILEGES ON DATABASE auth_service TO auth_user;
   \q
   ```

3. **Set environment variables**:
   ```bash
   export DB_DRIVER=postgres
   export DB_HOST=localhost
   export DB_PORT=5432
   export DB_USER=auth_user
   export DB_PASSWORD=your_password
   export DB_NAME=auth_service
   export DB_SSLMODE=disable
   ```

## 🔧 Configuration

### Environment Variables

Copy the example environment file and modify it:

```bash
cp env.example .env
```

Edit `.env` with your PostgreSQL settings:

```env
# Database Configuration
DB_DRIVER=postgres
DB_HOST=localhost
DB_PORT=5432
DB_USER=your_user
DB_PASSWORD=your_password
DB_NAME=auth_service
DB_SSLMODE=disable
DB_MAX_CONNS=10
```

### Connection String Format

The service automatically builds the connection string from individual parameters:

```
host=localhost port=5432 user=postgres password=password dbname=auth_service sslmode=disable
```

## 🧪 Testing PostgreSQL Connection

1. **Test database connection**:
   ```bash
   psql -h localhost -U postgres -d auth_service
   ```

2. **Test the auth service**:
   ```bash
   # Register a user
   curl -X POST http://localhost:8081/auth/register \
     -H "Content-Type: application/json" \
     -d '{"username":"testuser","email":"test@example.com","password":"password123"}'
   
   # Login
   curl -X POST http://localhost:8081/auth/login \
     -H "Content-Type: application/json" \
     -d '{"username":"testuser","password":"password123"}'
   ```

## 🚀 Production Setup

### Environment Variables for Production

```bash
export DB_DRIVER=postgres
export DB_HOST=your-production-db-host
export DB_PORT=5432
export DB_USER=your-production-user
export DB_PASSWORD=your-secure-password
export DB_NAME=auth_service
export DB_SSLMODE=require
export DB_MAX_CONNS=20
export JWT_SECRET=your-super-secure-production-secret
```

### Docker Compose for Production

```yaml
version: '3.8'
services:
  auth-service:
    build: .
    ports:
      - "8081:8081"
    environment:
      - DB_DRIVER=postgres
      - DB_HOST=postgres
      - DB_PORT=5432
      - DB_USER=postgres
      - DB_PASSWORD=your-secure-password
      - DB_NAME=auth_service
      - DB_SSLMODE=require
      - JWT_SECRET=your-super-secure-production-secret
    depends_on:
      - postgres
    restart: unless-stopped

  postgres:
    image: postgres:15-alpine
    environment:
      - POSTGRES_DB=auth_service
      - POSTGRES_USER=postgres
      - POSTGRES_PASSWORD=your-secure-password
    volumes:
      - postgres_data:/var/lib/postgresql/data
    restart: unless-stopped

volumes:
  postgres_data:
```

## 🔍 Troubleshooting

### Common Issues

1. **Connection refused**:
   - Check if PostgreSQL is running
   - Verify host and port settings
   - Check firewall settings

2. **Authentication failed**:
   - Verify username and password
   - Check pg_hba.conf for authentication settings

3. **Database does not exist**:
   - Create the database manually
   - Check database name in environment variables

### Useful Commands

```bash
# Check PostgreSQL status
sudo systemctl status postgresql

# Connect to PostgreSQL
psql -h localhost -U postgres

# List databases
\l

# List users
\du

# Check connection from auth service
make run-postgres
```

## 📊 Performance Tips

1. **Connection Pooling**: The service uses connection pooling with configurable limits
2. **Indexes**: Automatic creation of indexes on username and email fields
3. **SSL**: Use `sslmode=require` for production
4. **Monitoring**: Use the `/health` and `/metrics` endpoints

## 🔒 Security Considerations

1. **Use strong passwords** for database users
2. **Enable SSL** in production (`sslmode=require`)
3. **Limit database user privileges** to only what's needed
4. **Use environment variables** for sensitive configuration
5. **Regular backups** of your PostgreSQL database 