# 🛠️ MT4 Pumping API - Maintenance Guide

## 📋 **Table of Contents**
1. [Project Structure](#project-structure)
2. [Getting Started](#getting-started)
3. [Development Workflow](#development-workflow)
4. [Code Organization](#code-organization)
5. [Testing & Debugging](#testing--debugging)
6. [Deployment](#deployment)
7. [Troubleshooting](#troubleshooting)
8. [Performance Tuning](#performance-tuning)

## 🏗️ **Project Structure**

### **Core Application (`internal/`)**
```
internal/
├── config/          # Configuration management & validation
├── mt/              # MT4 integration & connection management
└── valkey/          # Redis client with circuit breaker pattern
```

**Key Files:**
- `internal/config/config.go` - Environment-based configuration
- `internal/mt/mt_manager.go` - MT4 connection & retry logic
- `internal/mt/pump_receiver.go` - Data processing & Redis publishing
- `internal/valkey/client.go` - Redis client with fault tolerance

### **Shared Packages (`pkg/`)**
```
pkg/
└── logger/          # Enhanced logging system
```

### **Development Tools (`tools/`)**
```
tools/
├── performance-monitor/     # Real-time performance monitoring
├── memory-monitor/          # Memory usage tracking
├── reconnection-tester/     # MT4 connection testing
└── README.md                # Tools documentation
```

### **Production Monitoring (`monitoring/`)**
```
monitoring/
└── prometheus.yml           # Metrics collection configuration
```

## 🚀 **Getting Started**

### **1. Prerequisites**
```bash
# Required software
- Go 1.24.2+
- Docker & Docker Compose
- MT4 Terminal (for testing)
- Redis server
```

### **2. Environment Setup**
```bash
# Copy environment template
cp .env.example .env

# Edit configuration
nano .env

# Install dependencies
go mod tidy
```

### **3. Run Application**
```bash
# Development mode
go run main.go

# Build and run
go build -o mt4-pumping-api.exe main.go
./mt4-pumping-api.exe

# Docker mode
docker-compose up -d
```

## 🔄 **Development Workflow**

### **1. Code Changes**
```bash
# 1. Make changes to source code
# 2. Run tests
go test ./...

# 3. Check for linting issues
go vet ./...

# 4. Build to verify
go build ./...

# 5. Commit changes
git add .
git commit -m "feat: description of changes"
```

### **2. Testing Changes**
```bash
# Run performance monitor
go run tools/performance-monitor/main.go

# Run memory monitor
go run tools/memory-monitor/main.go

# Run reconnection tester
go run tools/reconnection-tester/main.go
```

### **3. Code Quality Checks**
```bash
# Linting
go vet ./...

# Formatting
go fmt ./...

# Dependencies
go mod tidy
go mod verify
```

## 📚 **Code Organization**

### **Entry Point (`main.go`)**
- **Application struct** - Main application lifecycle
- **Connection manager** - MT4 connection management
- **Health monitoring** - Application health checks
- **Graceful shutdown** - Proper resource cleanup

### **Configuration (`internal/config/`)**
- **Environment-based** - Load from .env files
- **Validation** - Runtime configuration validation
- **Defaults** - Sensible default values
- **Structured** - Type-safe configuration

### **MT4 Integration (`internal/mt/`)**
- **Connection management** - Automatic reconnection
- **Retry logic** - Exponential backoff
- **Health monitoring** - Ping-based checks
- **Metrics collection** - Performance tracking

### **Redis Client (`internal/valkey/`)**
- **Circuit breaker** - Fault tolerance
- **Connection pooling** - Performance optimization
- **Metrics tracking** - Operation monitoring
- **Error handling** - Comprehensive error management

### **Data Processing (`internal/mt/pump_receiver.go`)**
- **Worker pools** - Concurrent processing
- **Batch operations** - Redis pipelining
- **Object pooling** - Memory optimization
- **Throttling** - Rate limiting

## 🧪 **Testing & Debugging**

### **1. Performance Testing**
```bash
# Monitor application performance
go run tools/performance-monitor/main.go

# Expected output:
# 📊 Performance Stats (Uptime: 5s)
# ├─ Memory: 28 MB allocated, 29 MB total, 32 MB system
# ├─ GC: 2 collections
# ├─ Goroutines: 15
```

### **2. Memory Testing**
```bash
# Monitor memory usage
go run tools/memory-monitor/main.go

# Expected output:
# Time       Memory (MB)     Growth (MB)     Peak (MB)       Status
# 0s         28.8            0.0             28.8            ✅ OK
```

### **3. Reconnection Testing**
```bash
# Test MT4 reconnection
go run tools/reconnection-tester/main.go

# Expected output:
# 🧪 Testing MT4 Reconnection Behavior
# ✅ Found process: PID 19360, Memory: 28.8 MB
```

### **4. Debugging Tips**
```bash
# Enable debug logging
export LOG_LEVEL=debug

# Check application logs
tail -f logs/$(date +%Y%m%d).log

# Monitor system resources
docker stats mt4-pumping-api
```

## 🚀 **Deployment**

### **1. Local Development**
```bash
# Run with hot reload
go run main.go

# Build optimized binary
go build -ldflags="-w -s" -o mt4-pumping-api.exe main.go
```

### **2. Docker Development**
```bash
# Build and run
docker-compose up --build

# View logs
docker-compose logs -f mt4-pumping-api
```

### **3. Production Deployment**
```bash
# Production build
docker-compose -f docker-compose.yml up -d

# Scale services
docker-compose up -d --scale mt4-pumping-api=3

# Health check
curl http://localhost:8080/health
```

## 🔧 **Troubleshooting**

### **Common Issues**

#### **1. MT4 Connection Problems**
```bash
# Check connection status
docker-compose logs mt4-pumping-api | grep "MT4"

# Verify credentials
docker exec mt4-pumping-api env | grep MT4

# Check network connectivity
docker exec mt4-pumping-api ping your-broker.com
```

#### **2. Redis Connection Issues**
```bash
# Check Redis health
docker exec mt4-redis redis-cli ping

# Check circuit breaker state
docker-compose logs mt4-pumping-api | grep "circuit breaker"

# Reset circuit breaker
# Restart application or check logs for auto-reset
```

#### **3. Memory Issues**
```bash
# Check memory usage
docker stats mt4-pumping-api

# Monitor goroutines
go run tools/performance-monitor/main.go

# Check for memory leaks
go run tools/memory-monitor/main.go
```

### **Debug Commands**
```bash
# Application health
curl http://localhost:8080/health

# Process information
docker exec mt4-pumping-api ps aux

# Resource usage
docker exec mt4-pumping-api top

# Log analysis
docker-compose logs mt4-pumping-api | grep ERROR
```

## ⚡ **Performance Tuning**

### **1. Configuration Tuning**
```bash
# Edit .env file
nano .env

# Key performance settings:
WORKER_COUNT=4              # Number of worker goroutines
BATCH_SIZE=100              # Redis batch size
QUEUE_SIZE=10000            # Message queue size
PRICE_UPDATE_THROTTLE=100ms # Price update throttling
GOMEMLIMIT=500MB            # Memory limit
GOGC=100                    # GC percentage
```

### **2. Runtime Optimization**
```bash
# Set Go runtime variables
export GOMEMLIMIT=500MB
export GOGC=100
export GOMAXPROCS=4

# Monitor performance
go run tools/performance-monitor/main.go
```

### **3. Scaling Strategies**
```bash
# Horizontal scaling
docker-compose up -d --scale mt4-pumping-api=3

# Load balancing
# Use external load balancer (nginx, haproxy)

# Resource limits
# Adjust in docker-compose.yml
```

## 📊 **Monitoring & Metrics**

### **1. Application Metrics**
- **MT4 Connection Status** - Connection health
- **Redis Performance** - Operation success rates
- **Memory Usage** - Resource utilization
- **Throughput** - Messages per second

### **2. Prometheus Integration**
```bash
# Access metrics
curl http://localhost:8080/metrics

# Prometheus dashboard
http://localhost:9090

# Grafana dashboard
http://localhost:3000 (admin/admin)
```

### **3. Log Analysis**
```bash
# Real-time logs
docker-compose logs -f mt4-pumping-api

# Log filtering
docker-compose logs mt4-pumping-api | grep ERROR
docker-compose logs mt4-pumping-api | grep "MT4"

# Log rotation
# Configured in docker-compose.yml
```

## 🔄 **Maintenance Tasks**

### **Daily Tasks**
- [ ] Check application health
- [ ] Monitor error rates
- [ ] Review performance metrics
- [ ] Check disk space (logs)

### **Weekly Tasks**
- [ ] Review application logs
- [ ] Check for memory leaks
- [ ] Verify backup procedures
- [ ] Update dependencies

### **Monthly Tasks**
- [ ] Performance review
- [ ] Security updates
- [ ] Capacity planning
- [ ] Documentation updates

## 📞 **Support & Resources**

### **Documentation**
- [README.md](./README.md) - Project overview
- [tools/README.md](./tools/README.md) - Development tools
- [.env.example](./.env.example) - Configuration template

### **Key Contacts**
- **Development Team** - Code changes & features
- **DevOps Team** - Deployment & infrastructure
- **QA Team** - Testing & validation

### **Useful Commands**
```bash
# Quick health check
docker-compose ps

# Restart application
docker-compose restart mt4-pumping-api

# View all logs
docker-compose logs

# Clean up resources
docker-compose down
docker system prune -f
```

---

**Last Updated**: August 21, 2025  
**Version**: 1.0.0  
**Maintainer**: Development Team
