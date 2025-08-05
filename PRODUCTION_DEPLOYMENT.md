# Production Deployment Guide

This guide will help you deploy the auth service to production with CI/CD, monitoring, and security.

## 🏗️ Architecture Overview

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Nginx (SSL)   │    │   Prometheus    │    │     Grafana     │
│   Port: 80,443  │    │   Port: 9090    │    │   Port: 3000    │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                       │                       │
         └───────────────────────┼───────────────────────┘
                                 │
                    ┌─────────────────┐
                    │  Auth Service   │
                    │   Port: 8081    │
                    └─────────────────┘
                                 │
                    ┌─────────────────┐
                    │   PostgreSQL    │
                    │   Port: 5432    │
                    └─────────────────┘
```

## 🚀 Prerequisites

### VPS Requirements
- **OS:** Ubuntu 20.04+ or CentOS 8+
- **RAM:** Minimum 2GB (4GB recommended)
- **Storage:** 20GB+ available space
- **CPU:** 2+ cores
- **Network:** Public IP with ports 80, 443, 8081, 3000, 9090 open

### Software Requirements
```bash
# Update system
sudo apt update && sudo apt upgrade -y

# Install Docker and Docker Compose
curl -fsSL https://get.docker.com -o get-docker.sh
sudo sh get-docker.sh
sudo usermod -aG docker $USER

# Install Docker Compose
sudo curl -L "https://github.com/docker/compose/releases/download/v2.20.0/docker-compose-$(uname -s)-$(uname -m)" -o /usr/local/bin/docker-compose
sudo chmod +x /usr/local/bin/docker-compose

# Install additional tools
sudo apt install -y curl wget git openssl
```

## 🔧 GitHub Secrets Setup

Add these secrets to your GitHub repository:

1. Go to your repository → Settings → Secrets and variables → Actions
2. Add the following secrets:

```
VPS_HOST=your-vps-ip-address
VPS_USERNAME=your-username
VPS_SSH_KEY=your-private-ssh-key
VPS_PORT=22
```

### Generate SSH Key
```bash
# Generate SSH key pair
ssh-keygen -t rsa -b 4096 -C "your-email@example.com"

# Copy public key to VPS
ssh-copy-id username@your-vps-ip

# Copy private key content for GitHub secret
cat ~/.ssh/id_rsa
```

## 📦 Manual Deployment

### Step 1: Clone Repository
```bash
git clone https://github.com/your-username/auth-service.git
cd auth-service
```

### Step 2: Set Up Environment
```bash
# Copy environment file
cp env.example .env

# Edit environment variables
nano .env
```

**Production .env example:**
```env
# Server Configuration
PORT=8081
HOST=0.0.0.0

# Database Configuration
DB_DRIVER=postgres
DB_HOST=postgres
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your-secure-password
DB_NAME=auth_service
DB_SSLMODE=require
DB_MAX_CONNS=20

# JWT Configuration
JWT_SECRET=your-super-secure-production-secret
JWT_EXPIRY_HOURS=168

# Monitoring
GRAFANA_PASSWORD=your-grafana-password
```

### Step 3: Deploy with Docker Compose
```bash
# Start all services
docker-compose -f docker-compose.prod.yml up -d

# Check service status
docker-compose -f docker-compose.prod.yml ps

# View logs
docker-compose -f docker-compose.prod.yml logs -f
```

### Step 4: Verify Deployment
```bash
# Health check
curl -f https://your-domain/health

# Test API
curl -X POST https://your-domain/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"test","email":"test@example.com","password":"password123"}'
```

## 🔄 CI/CD Deployment

### Automatic Deployment
1. Push to `main` branch
2. GitHub Actions will automatically deploy to your VPS
3. Monitor deployment in GitHub Actions tab

### Manual Deployment Trigger
1. Go to GitHub repository → Actions
2. Select "Deploy to Production" workflow
3. Click "Run workflow" → "Run workflow"

## 📊 Monitoring Setup

### Prometheus
- **URL:** `https://your-domain/prometheus/`
- **Default Port:** 9090
- **Configuration:** `monitoring/prometheus.yml`

### Grafana
- **URL:** `https://your-domain/grafana/`
- **Default Port:** 3000
- **Default Credentials:** admin / (password from .env)

### Metrics Available
- HTTP request count and duration
- Auth service operation metrics
- Database connection metrics
- System resource usage

## 🔒 Security Configuration

### SSL/TLS Setup
```bash
# For production, use Let's Encrypt
sudo apt install certbot python3-certbot-nginx

# Get SSL certificate
sudo certbot --nginx -d your-domain.com

# Auto-renewal
sudo crontab -e
# Add: 0 12 * * * /usr/bin/certbot renew --quiet
```

### Firewall Configuration
```bash
# Install UFW
sudo apt install ufw

# Configure firewall
sudo ufw default deny incoming
sudo ufw default allow outgoing
sudo ufw allow ssh
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp
sudo ufw enable
```

### Security Headers
Nginx is configured with security headers:
- X-Frame-Options: DENY
- X-Content-Type-Options: nosniff
- X-XSS-Protection: 1; mode=block
- Strict-Transport-Security: max-age=31536000

## 🛠️ Maintenance

### Backup Database
```bash
# Create backup
docker exec postgres pg_dump -U postgres auth_service > backup.sql

# Restore backup
docker exec -i postgres psql -U postgres auth_service < backup.sql
```

### Update Application
```bash
# Pull latest changes
git pull origin main

# Rebuild and restart
docker-compose -f docker-compose.prod.yml down
docker-compose -f docker-compose.prod.yml up -d --build
```

### Monitor Logs
```bash
# View all logs
docker-compose -f docker-compose.prod.yml logs -f

# View specific service logs
docker-compose -f docker-compose.prod.yml logs -f auth-service
```

## 🔍 Troubleshooting

### Common Issues

1. **Service won't start:**
   ```bash
   # Check logs
   docker-compose -f docker-compose.prod.yml logs auth-service
   
   # Check environment variables
   docker-compose -f docker-compose.prod.yml config
   ```

2. **Database connection failed:**
   ```bash
   # Check PostgreSQL logs
   docker-compose -f docker-compose.prod.yml logs postgres
   
   # Test database connection
   docker exec -it postgres psql -U postgres -d auth_service
   ```

3. **SSL certificate issues:**
   ```bash
   # Check certificate validity
   openssl x509 -in nginx/ssl/cert.pem -text -noout
   
   # Regenerate certificates
   rm nginx/ssl/*
   openssl req -x509 -nodes -days 365 -newkey rsa:2048 \
     -keyout nginx/ssl/key.pem \
     -out nginx/ssl/cert.pem
   ```

### Performance Monitoring
```bash
# Check resource usage
docker stats

# Monitor disk usage
df -h

# Check memory usage
free -h
```

## 📈 Scaling

### Horizontal Scaling
```bash
# Scale auth service
docker-compose -f docker-compose.prod.yml up -d --scale auth-service=3

# Add load balancer
# Use nginx with upstream configuration
```

### Database Scaling
```bash
# Set up PostgreSQL replication
# Configure read replicas
# Use connection pooling
```

## 🆘 Support

For issues and questions:
1. Check the logs: `docker-compose logs -f`
2. Verify configuration: `docker-compose config`
3. Test endpoints: `curl -f https://your-domain/health`
4. Check monitoring: Grafana dashboard
5. Review this documentation

## 📋 Checklist

- [ ] VPS requirements met
- [ ] Docker and Docker Compose installed
- [ ] GitHub secrets configured
- [ ] Environment variables set
- [ ] SSL certificates configured
- [ ] Firewall configured
- [ ] Monitoring setup
- [ ] Backup strategy implemented
- [ ] Health checks passing
- [ ] Security headers enabled 