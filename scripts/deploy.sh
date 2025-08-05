#!/bin/bash

# Production Deployment Script for Auth Service
# Usage: ./scripts/deploy.sh

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Configuration
DEPLOY_DIR="/opt/auth-service"
BACKUP_DIR="/opt/backups"
SERVICE_NAME="auth-service"

echo -e "${GREEN}🚀 Starting production deployment...${NC}"

# Check if running as root
if [[ $EUID -eq 0 ]]; then
   echo -e "${RED}❌ This script should not be run as root${NC}"
   exit 1
fi

# Create necessary directories
echo -e "${YELLOW}📁 Creating directories...${NC}"
sudo mkdir -p $DEPLOY_DIR
sudo mkdir -p $BACKUP_DIR
sudo mkdir -p $DEPLOY_DIR/monitoring
sudo mkdir -p $DEPLOY_DIR/nginx/ssl

# Set ownership
sudo chown -R $USER:$USER $DEPLOY_DIR
sudo chown -R $USER:$USER $BACKUP_DIR

# Backup current version
if [ -f "$DEPLOY_DIR/auth-service" ]; then
    echo -e "${YELLOW}💾 Creating backup...${NC}"
    BACKUP_FILE="$BACKUP_DIR/auth-service-$(date +%Y%m%d_%H%M%S).tar.gz"
    tar -czf $BACKUP_FILE -C $DEPLOY_DIR .
    echo -e "${GREEN}✅ Backup created: $BACKUP_FILE${NC}"
fi

# Stop existing services
echo -e "${YELLOW}🛑 Stopping existing services...${NC}"
cd $DEPLOY_DIR
docker-compose -f docker-compose.prod.yml down || true

# Extract new version
echo -e "${YELLOW}📦 Extracting new version...${NC}"
tar -xzf auth-service.tar.gz
chmod +x auth-service

# Set up environment variables
if [ ! -f .env ]; then
    echo -e "${YELLOW}⚙️ Creating environment file...${NC}"
    cp .env.example .env
    
    # Generate secure passwords
    DB_PASSWORD=$(openssl rand -base64 32)
    JWT_SECRET=$(openssl rand -base64 64)
    GRAFANA_PASSWORD=$(openssl rand -base64 16)
    
    # Update .env file
    sed -i "s/DB_PASSWORD=.*/DB_PASSWORD=$DB_PASSWORD/" .env
    sed -i "s/JWT_SECRET=.*/JWT_SECRET=$JWT_SECRET/" .env
    sed -i "s/GRAFANA_PASSWORD=.*/GRAFANA_PASSWORD=$GRAFANA_PASSWORD/" .env
    
    echo -e "${GREEN}✅ Environment configured${NC}"
fi

# Set up SSL certificates (self-signed for development)
if [ ! -f nginx/ssl/cert.pem ]; then
    echo -e "${YELLOW}🔐 Generating SSL certificates...${NC}"
    mkdir -p nginx/ssl
    openssl req -x509 -nodes -days 365 -newkey rsa:2048 \
        -keyout nginx/ssl/key.pem \
        -out nginx/ssl/cert.pem \
        -subj "/C=US/ST=State/L=City/O=Organization/CN=localhost"
    echo -e "${GREEN}✅ SSL certificates generated${NC}"
fi

# Start services
echo -e "${YELLOW}🚀 Starting services...${NC}"
docker-compose -f docker-compose.prod.yml up -d

# Wait for services to be ready
echo -e "${YELLOW}⏳ Waiting for services to be ready...${NC}"
sleep 30

# Health check
echo -e "${YELLOW}🏥 Performing health check...${NC}"
if curl -f http://localhost:8081/health > /dev/null 2>&1; then
    echo -e "${GREEN}✅ Health check passed${NC}"
else
    echo -e "${RED}❌ Health check failed${NC}"
    echo -e "${YELLOW}📋 Service logs:${NC}"
    docker-compose -f docker-compose.prod.yml logs auth-service
    exit 1
fi

# Test metrics endpoint
echo -e "${YELLOW}📊 Testing metrics endpoint...${NC}"
if curl -f http://localhost:8081/metrics > /dev/null 2>&1; then
    echo -e "${GREEN}✅ Metrics endpoint working${NC}"
else
    echo -e "${RED}❌ Metrics endpoint failed${NC}"
fi

# Display service information
echo -e "${GREEN}🎉 Deployment completed successfully!${NC}"
echo -e "${YELLOW}📋 Service Information:${NC}"
echo -e "   Auth Service: https://$(hostname -I | awk '{print $1}'):8081"
echo -e "   Grafana: https://$(hostname -I | awk '{print $1}'):3000"
echo -e "   Prometheus: https://$(hostname -I | awk '{print $1}'):9090"
echo -e "   Nginx: https://$(hostname -I | awk '{print $1}')"
echo -e ""
echo -e "${YELLOW}🔑 Default Credentials:${NC}"
echo -e "   Grafana: admin / $(grep GRAFANA_PASSWORD .env | cut -d'=' -f2)"
echo -e ""
echo -e "${YELLOW}📊 Monitoring URLs:${NC}"
echo -e "   Health Check: https://$(hostname -I | awk '{print $1}')/health"
echo -e "   API Docs: https://$(hostname -I | awk '{print $1}')/auth/"
echo -e ""
echo -e "${GREEN}✅ Production deployment complete!${NC}" 