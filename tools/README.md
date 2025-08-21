# 🛠️ MT4 Pumping API - Development Tools

Koleksi tools untuk development, testing, dan monitoring aplikasi MT4 Pumping API.

## 📁 **Struktur Tools**

```
tools/
├── performance-monitor/     # Performance monitoring tool
├── memory-monitor/         # Memory usage monitoring
├── reconnection-tester/    # MT4 reconnection testing
└── README.md              # This file
```

## 🧪 **Performance Monitor**

Tool untuk monitoring performance aplikasi secara real-time.

### **Fitur**:
- Memory usage monitoring
- Goroutine count tracking
- GC statistics
- Memory leak detection
- Performance metrics collection

### **Cara Penggunaan**:
```bash
# Run performance monitor
go run tools/performance-monitor/main.go

# Build standalone binary
go build -o perf-monitor tools/performance-monitor/main.go
./perf-monitor
```

### **Output**:
```
📊 Performance Stats (Uptime: 5s)
├─ Memory: 28 MB allocated, 29 MB total, 32 MB system
├─ GC: 2 collections
├─ Goroutines: 15
├─ Memory Δ: +0 MB
└─ Goroutines Δ: +0
```

## 📊 **Memory Monitor**

Tool untuk monitoring memory usage aplikasi MT4 Pumping API.

### **Fitur**:
- Real-time memory monitoring
- Memory growth tracking
- Memory leak detection
- Process health monitoring
- Performance analysis

### **Cara Penggunaan**:
```bash
# Run memory monitor
go run tools/memory-monitor/main.go

# Build standalone binary
go build -o mem-monitor tools/memory-monitor/main.go
./mem-monitor
```

### **Output**:
```
Time       Memory (MB)     Growth (MB)     Peak (MB)       Status
----------------------------------------------------------------------
0s         28.8            0.0             28.8            ✅ OK
10s        28.4            -0.4            28.8            ✅ OK
20s        28.4            -0.4            28.8            ✅ OK
```

## 🔌 **Reconnection Tester**

Tool untuk testing kemampuan reconnection aplikasi MT4.

### **Fitur**:
- Real-time reconnection monitoring
- Connection loss simulation
- Memory usage during reconnection
- Performance analysis
- Detailed reporting

### **Cara Penggunaan**:
```bash
# Run reconnection tester
go run tools/reconnection-tester/main.go

# Build standalone binary
go build -o reconnect-test tools/reconnection-tester/main.go
./reconnect-test
```

### **Output**:
```
🧪 Testing MT4 Reconnection Behavior
Duration: 5m0s
Log file: reconnection_test.log

[12:55:00] ✅ Process running - PID: 19360, Memory: 28.8 MB (+0.0 MB)
[12:55:05] ✅ Process running - PID: 19360, Memory: 28.4 MB (-0.4 MB)
```

## 🚀 **Quick Start**

### **1. Build All Tools**:
```bash
# Build performance monitor
go build -o tools/perf-monitor tools/performance-monitor/main.go

# Build memory monitor
go build -o tools/mem-monitor tools/memory-monitor/main.go

# Build reconnection tester
go build -o tools/reconnect-test tools/reconnection-tester/main.go
```

### **2. Run Tools**:
```bash
# Performance monitoring
./tools/perf-monitor

# Memory monitoring
./tools/mem-monitor

# Reconnection testing
./tools/reconnect-test
```

### **3. Development Mode**:
```bash
# Run directly with go run
go run tools/performance-monitor/main.go
go run tools/memory-monitor/main.go
go run tools/reconnection-tester/main.go
```

## 📈 **Use Cases**

### **Development Testing**:
- Monitor memory usage during development
- Test reconnection capabilities
- Performance benchmarking
- Debug memory leaks

### **Production Monitoring**:
- Real-time performance monitoring
- Memory leak detection
- Connection health monitoring
- Performance metrics collection

### **Troubleshooting**:
- Identify performance bottlenecks
- Debug connection issues
- Memory leak investigation
- System health analysis

## 🔧 **Configuration**

### **Environment Variables**:
```bash
# Performance monitor settings
export PERF_MONITOR_DURATION=300s
export PERF_MONITOR_INTERVAL=5s

# Memory monitor settings
export MEM_MONITOR_DURATION=600s
export MEM_MONITOR_INTERVAL=10s

# Reconnection tester settings
export RECONNECT_TEST_DURATION=300s
export RECONNECT_LOG_LEVEL=info
```

### **Customization**:
Setiap tool dapat dikustomisasi dengan mengubah parameter di source code:
- Monitoring duration
- Check intervals
- Threshold values
- Output formats

## 📊 **Integration**

### **With Main Application**:
Tools ini dirancang untuk berjalan bersamaan dengan aplikasi utama:
```bash
# Terminal 1: Run main application
go run main.go

# Terminal 2: Run performance monitor
go run tools/performance-monitor/main.go

# Terminal 3: Run memory monitor
go run tools/memory-monitor/main.go
```

### **With Docker**:
```bash
# Run tools in separate containers
docker run --rm -it -v $(pwd):/app golang:1.24.2-alpine \
  sh -c "cd /app && go run tools/performance-monitor/main.go"
```

## 🚨 **Troubleshooting**

### **Common Issues**:

#### **Tool Not Found**:
```bash
# Ensure you're in the project root
cd /path/to/mt4-pumping-api-go

# Check tool exists
ls -la tools/performance-monitor/
```

#### **Build Errors**:
```bash
# Clean and rebuild
go clean
go mod tidy
go build ./...
```

#### **Permission Issues**:
```bash
# Make tools executable
chmod +x tools/*/main.go

# Run with proper permissions
sudo go run tools/performance-monitor/main.go
```

## 📚 **API Reference**

### **Performance Monitor**:
- `NewPerformanceMonitor(maxSamples int)`: Create new monitor
- `Start(ctx context.Context)`: Start monitoring
- `GenerateReport()`: Generate final report

### **Memory Monitor**:
- Real-time memory tracking
- Memory leak detection
- Performance analysis
- Health status reporting

### **Reconnection Tester**:
- Connection monitoring
- Reconnection testing
- Performance analysis
- Detailed logging

## 🔮 **Future Enhancements**

- **Web Dashboard**: Browser-based monitoring interface
- **Alerting**: Email/SMS notifications for issues
- **Data Export**: CSV/JSON export capabilities
- **Integration**: Prometheus/Grafana integration
- **Automation**: Automated testing and reporting

## 📄 **License**

Tools ini adalah bagian dari MT4 Pumping API project dan mengikuti license yang sama.

---

**Note**: Tools ini dirancang untuk development dan testing. Untuk production monitoring, gunakan tools yang lebih robust seperti Prometheus, Grafana, atau monitoring services.
