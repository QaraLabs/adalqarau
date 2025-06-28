# Deployment Guide

This guide covers the deployment of the DACA API in production environments.

## Table of Contents

- [Prerequisites](#prerequisites)
- [Docker Deployment](#docker-deployment)
- [Kubernetes Deployment](#kubernetes-deployment)
- [Environment Configuration](#environment-configuration)
- [Database Setup](#database-setup)
- [Load Balancing](#load-balancing)
- [SSL/TLS Configuration](#ssltls-configuration)
- [Monitoring Setup](#monitoring-setup)
- [Backup Strategy](#backup-strategy)
- [Security Considerations](#security-considerations)
- [Scaling](#scaling)
- [Troubleshooting](#troubleshooting)

## Prerequisites

### System Requirements

- **OS**: Linux (Ubuntu 20.04+ or CentOS 8+)
- **CPU**: Minimum 2 cores, recommended 4+ cores
- **RAM**: Minimum 4GB, recommended 8GB+
- **Storage**: Minimum 20GB SSD
- **Network**: Static IP address, open ports 80, 443

### Dependencies

- Docker 20.10+
- Docker Compose 2.0+
- PostgreSQL 13+
- MinIO/S3 compatible storage
- Make build tool

## Docker Deployment

### Single Node Deployment

1. **Clone the repository**:

```bash
git clone https://github.com/DACA-Project/daca-api.git
cd daca-api
```

2. **Configure environment**:

```bash
# Create .env file with required environment variables
cp .env.example .env
# Edit .env with your production values
```

3. **Deploy databases**:

```bash
make deploy-databases
```

4. **Deploy applications**:

```bash
make deploy
```

### Using Docker Compose Directly

The project provides separate compose files for different services:

```bash
# Start databases (PostgreSQL + MinIO)
docker-compose -f docker-compose.databases.yaml up -d

# Start applications (API server + background jobs)
docker-compose -f docker-compose.apps.yaml up -d
```

### Production Docker Deployment

The project uses a multi-container architecture:

#### Database Services (docker-compose.databases.yaml)

```yaml
services:
  db:
    image: postgres:latest
    ports:
      - "5432:5432"
    environment:
      POSTGRES_PASSWORD: ${DB_PASSWORD}
      POSTGRES_USER: ${DB_USER}
      POSTGRES_DB: ${DB_NAME}
      PGDATA: /data/postgres
    volumes:
      - db_data:/data/postgres
    networks:
      - daca-network

  minio:
    image: quay.io/minio/minio:RELEASE.2025-02-18T16-25-55Z
    command: server --console-address ":9001" /minio-data
    ports:
      - "9000:9000"
      - "9001:9001"
    environment:
      MINIO_ROOT_USER: ${MINIO_ROOT_USER}
      MINIO_ROOT_PASSWORD: ${MINIO_ROOT_PASSWORD}
    volumes:
      - minio-data:/minio-data
    networks:
      - daca-network
```

#### Application Services (docker-compose.apps.yaml)

```yaml
services:
  api:
    image: ghcr.io/daca-project/daca-api:main
    command: ./daca-api
    ports:
      - "7000:7000"  # HTTP server
      - "7003:7003"  # gRPC server
    environment:
      DB_HOST: db
      DB_USER: ${DB_USER}
      DB_PASSWORD: ${DB_PASSWORD}
      DB_NAME: ${DB_NAME}
      MINIO_ACCESS_KEY: ${MINIO_ACCESS}
      MINIO_SECRET_KEY: ${MINIO_SECRET}
    networks:
      - daca-network

  jobs:
    image: ghcr.io/daca-project/daca-api:main
    command: ./daca-jobs  # Background job processor
    environment:
      DB_HOST: db
      DB_USER: ${DB_USER}
      DB_PASSWORD: ${DB_PASSWORD}
      DB_NAME: ${DB_NAME}
    networks:
      - daca-network
```

## Kubernetes Deployment

### Namespace Setup

```yaml
# k8s/namespace.yaml
apiVersion: v1
kind: Namespace
metadata:
  name: daca-api
```

### ConfigMap

```yaml
# k8s/configmap.yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: daca-api-config
  namespace: daca-api
data:
  config.yaml: |
    server:
      grpc_port: 9090
      http_port: 8080
      read_timeout: 30s
      write_timeout: 30s
    database:
      host: postgres-service
      port: 5432
      name: daca_api
      user: daca_user
      password: ${DB_PASSWORD}
    redis:
      host: redis-service
      port: 6379
    s3:
      endpoint: minio-service:9000
      access_key: ${MINIO_ACCESS_KEY}
      secret_key: ${MINIO_SECRET_KEY}
```

### Deployment

```yaml
# k8s/deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: daca-api
  namespace: daca-api
spec:
  replicas: 3
  selector:
    matchLabels:
      app: daca-api
  template:
    metadata:
      labels:
        app: daca-api
    spec:
      containers:
      - name: daca-api
        image: daca-api:latest
        ports:
        - containerPort: 8080
        - containerPort: 9090
        env:
        - name: CONFIG_PATH
          value: /app/config/config.yaml
        volumeMounts:
        - name: config
          mountPath: /app/config
        resources:
          requests:
            memory: "512Mi"
            cpu: "250m"
          limits:
            memory: "1Gi"
            cpu: "500m"
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /ready
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
      volumes:
      - name: config
        configMap:
          name: daca-api-config
```

### Service

```yaml
# k8s/service.yaml
apiVersion: v1
kind: Service
metadata:
  name: daca-api-service
  namespace: daca-api
spec:
  selector:
    app: daca-api
  ports:
  - name: http
    port: 80
    targetPort: 8080
  - name: grpc
    port: 9090
    targetPort: 9090
  type: ClusterIP
```

### Ingress

```yaml
# k8s/ingress.yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: daca-api-ingress
  namespace: daca-api
  annotations:
    nginx.ingress.kubernetes.io/ssl-redirect: "true"
    nginx.ingress.kubernetes.io/grpc-backend: "true"
spec:
  tls:
  - hosts:
    - api.daca.example.com
    secretName: daca-api-tls
  rules:
  - host: api.daca.example.com
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: daca-api-service
            port:
              number: 80
```

## Environment Configuration

### Production Environment Variables

```bash
# Database Configuration
DB_HOST=localhost
DB_USER=daca_user
DB_PASSWORD=secure_password
DB_NAME=daca_api

# MinIO Configuration
MINIO_ENDPOINT=localhost:9000
MINIO_ACCESS_KEY=your_access_key
MINIO_SECRET_KEY=your_secret_key
MINIO_BUCKET=daca-files
MINIO_PUBLIC_URL=http://localhost:9000

# For docker-compose.databases.yaml
MINIO_ROOT_USER=minioadmin
MINIO_ROOT_PASSWORD=minioadmin

# For docker-compose.apps.yaml  
MINIO_ACCESS=minioadmin
MINIO_SECRET=minioadmin

# External API Configuration (Government Data)
GZ_BASE_URL=https://api.goszakup.gov.kz
GZ_TOKEN=your_government_api_token

# JWT Authentication
JWT_AUTH_KEY=your_jwt_secret_key

# Application Configuration
CONFIG_PATH=/app/config/config.yaml  # For containerized deployment
```

## Database Setup

### Migration Process

Migrations are automatically applied when the application starts. The project uses Goose for database migrations.

**Manual migration management:**

1. **Run migrations manually**:

```bash
# Using goose directly
goose -dir migrations postgres "user=daca_user password=secure_password dbname=daca_api sslmode=disable" up

# Or using the application's migration functionality
./daca-api -migrate
```

2. **Verify migration status**:

```bash
goose -dir migrations postgres "user=daca_user password=secure_password dbname=daca_api sslmode=disable" status
```

**Migration files are located in `migrations/` directory with the pattern:**
- `YYYYMMDDHHMMSS_description.sql`

### Database Tuning

```sql
-- postgresql.conf optimizations
shared_buffers = '256MB'
effective_cache_size = '1GB'
work_mem = '4MB'
maintenance_work_mem = '64MB'
max_connections = 100
```

## Load Balancing

### Nginx Configuration

```nginx
# /etc/nginx/sites-available/daca-api
upstream daca_api_backend {
    server 127.0.0.1:7000;  # HTTP API port
    # Add more instances for load balancing
    # server 127.0.0.1:7001;
    # server 127.0.0.1:7002;
}

upstream daca_grpc_backend {
    server 127.0.0.1:7003;  # gRPC API port
    # Add more instances for load balancing
    # server 127.0.0.1:7004;
    # server 127.0.0.1:7005;
}

server {
    listen 80;
    server_name api.daca.example.com;
    return 301 https://$server_name$request_uri;
}

server {
    listen 443 ssl http2;
    server_name api.daca.example.com;

    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;

    # HTTP API
    location / {
        proxy_pass http://daca_api_backend;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    # gRPC API
    location /grpc/ {
        grpc_pass grpc://daca_grpc_backend;
        grpc_set_header Host $host;
    }
}
```

## SSL/TLS Configuration

### Let's Encrypt with Certbot

```bash
# Install certbot
sudo apt-get install certbot python3-certbot-nginx

# Obtain certificate
sudo certbot --nginx -d api.daca.example.com

# Auto-renewal
sudo crontab -e
# Add: 0 12 * * * /usr/bin/certbot renew --quiet
```

## Monitoring Setup

### Prometheus Configuration

```yaml
# prometheus.yml
global:
  scrape_interval: 15s

scrape_configs:
  - job_name: 'daca-api'
    static_configs:
      - targets: ['localhost:7000']  # Correct HTTP port
    metrics_path: '/metrics'
    scrape_interval: 10s
```

### Grafana Dashboard

Key metrics to monitor:

- Request rate and latency
- Error rates
- Database connection pool
- Memory and CPU usage
- gRPC method performance

## Backup Strategy

### Database Backup

```bash
#!/bin/bash
# backup_db.sh

BACKUP_DIR="/backups/postgres"
DB_NAME="daca_api"
DATE=$(date +%Y%m%d_%H%M%S)

# Create backup
pg_dump -h localhost -U daca_user -d $DB_NAME > $BACKUP_DIR/daca_api_$DATE.sql

# Compress backup
gzip $BACKUP_DIR/daca_api_$DATE.sql

# Keep only last 7 days
find $BACKUP_DIR -name "*.sql.gz" -mtime +7 -delete
```

### S3 Backup

```bash
#!/bin/bash
# backup_s3.sh

aws s3 sync s3://daca-api-storage s3://daca-api-backup/$(date +%Y%m%d) --delete
```

## Security Considerations

### Firewall Configuration

```bash
# UFW configuration
sudo ufw allow 22/tcp     # SSH
sudo ufw allow 80/tcp     # HTTP
sudo ufw allow 443/tcp    # HTTPS
sudo ufw allow 7000/tcp   # DACA API HTTP (if exposed directly)
sudo ufw allow 7003/tcp   # DACA API gRPC (if exposed directly)
sudo ufw deny 5432/tcp    # PostgreSQL (internal only)
sudo ufw deny 9000/tcp    # MinIO (internal only)
sudo ufw deny 9001/tcp    # MinIO console (internal only)
sudo ufw enable
```

### Database Security

```sql
-- Create read-only user for monitoring
CREATE USER daca_monitor WITH PASSWORD 'monitor_password';
GRANT CONNECT ON DATABASE daca_api TO daca_monitor;
GRANT USAGE ON SCHEMA public TO daca_monitor;
GRANT SELECT ON ALL TABLES IN SCHEMA public TO daca_monitor;

-- Revoke unnecessary permissions
REVOKE ALL ON SCHEMA public FROM public;
```

### Application Security

- Use environment variables for secrets
- Enable CORS with specific origins
- Implement rate limiting
- Use secure JWT tokens
- Enable request logging
- Regular security updates

## Scaling

### Horizontal Scaling

1. **Load Balancer**: Use Nginx or cloud load balancer
2. **Multiple Instances**: Scale API instances behind load balancer
3. **Database**: Use read replicas for read-heavy workloads
4. **Cache**: Implement Redis cluster
5. **Storage**: Use distributed object storage

### Vertical Scaling

- Increase CPU and memory resources
- Optimize database queries
- Tune connection pools
- Implement caching strategies

## Troubleshooting

### Common Issues

#### High Memory Usage

```bash
# Check memory usage
free -h
docker stats

# Solutions:
# - Increase available memory
# - Optimize database queries
# - Tune connection pools
```

#### Database Connection Issues

```bash
# Check connections
SELECT count(*) FROM pg_stat_activity WHERE state = 'active';

# Solutions:
# - Increase max_connections
# - Tune connection pool settings
# - Check network connectivity
```

#### API Timeouts

```bash
# Check logs
docker logs daca-api

# Solutions:
# - Increase timeout values
# - Optimize slow queries
# - Add database indexes
```

### Log Analysis

```bash
# View application logs
docker logs -f daca-api

# Check error patterns
grep "ERROR" /var/log/daca-api/app.log | tail -100

# Monitor database logs
tail -f /var/log/postgresql/postgresql-13-main.log
```

### Performance Monitoring

```bash
# Check system resources
top
htop
iostat -x 1

# Check network
netstat -tulpn | grep :8080
ss -tulpn | grep :9090

# Check database performance
SELECT query, calls, total_time, mean_time 
FROM pg_stat_statements 
ORDER BY mean_time DESC 
LIMIT 10;
```

## Health Checks

### Application Health Endpoints

The DACA API provides these monitoring endpoints:

- `GET /swagger/` - API documentation (Swagger UI)
- gRPC health checks can be performed using grpcurl

### Monitoring Script

```bash
#!/bin/bash
# health_check.sh

API_URL="https://api.daca.example.com"

# Check HTTP endpoint (Swagger UI)
if curl -f -s "$API_URL/swagger/" > /dev/null; then
    echo "✓ HTTP API is healthy"
else
    echo "✗ HTTP API is down"
    exit 1
fi

# Check gRPC endpoint
if grpcurl -plaintext $API_URL:7003 list > /dev/null 2>&1; then
    echo "✓ gRPC API is healthy"
else
    echo "✗ gRPC API is down"
    exit 1
fi

# Check database connectivity
if docker exec daca-api-db pg_isready -U daca_user > /dev/null 2>&1; then
    echo "✓ Database is healthy"
else
    echo "✗ Database is down"
    exit 1
fi
```

## Maintenance

### Regular Maintenance Tasks

1. **Daily**:
   - Check application logs
   - Monitor disk space
   - Verify backups

2. **Weekly**:
   - Review performance metrics
   - Check for security updates
   - Analyze slow queries

3. **Monthly**:
   - Update dependencies
   - Review access logs
   - Capacity planning review

### Update Process

1. **Prepare**:
   - Create backup
   - Test in staging
   - Plan rollback strategy

2. **Deploy**:
   - Stop services
   - Update code/configuration
   - Run migrations
   - Start services

3. **Verify**:
   - Run health checks
   - Monitor logs
   - Verify functionality
