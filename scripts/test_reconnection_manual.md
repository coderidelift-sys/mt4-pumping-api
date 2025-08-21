# MT4 Pumping API - Manual Reconnection Test Guide

## 🧪 How to Test Reconnection Capability

### Method 1: Network Disconnection Test
1. **Identify Network Adapter**:
   ```cmd
   ipconfig
   ```
   Note your active network adapter name.

2. **Disable Network Adapter**:
   ```cmd
   netsh interface set interface "Wi-Fi" admin=disable
   ```
   Replace "Wi-Fi" with your adapter name.

3. **Monitor Application Logs**:
   - Watch for "Lost connection to MT4 server" messages
   - Look for "Attempting to connect to MT4" messages

4. **Re-enable Network**:
   ```cmd
   netsh interface set interface "Wi-Fi" admin=enable
   ```

5. **Verify Reconnection**:
   - Check for "Successfully connected to MT4" messages
   - Verify PID remains the same (no restart required)

### Method 2: Firewall Block Test
1. **Block MT4 Port**:
   ```cmd
   netsh advfirewall firewall add rule name="Block MT4" dir=out action=block protocol=TCP remoteport=443
   ```

2. **Wait for Disconnection**: 30-60 seconds

3. **Unblock Port**:
   ```cmd
   netsh advfirewall firewall delete rule name="Block MT4"
   ```

4. **Monitor Reconnection**: Should happen automatically

### Method 3: MT4 Server Simulation
1. **Change MT4 Server to Invalid**:
   - Stop application
   - Edit .env: `SERVER=invalid.server.com:443`
   - Start application
   - Observe connection failures and retry attempts

2. **Restore Valid Server**:
   - Stop application
   - Restore .env: `SERVER=23.106.253.235:443`
   - Start application
   - Verify successful connection

## 📊 Expected Behavior (Enhanced Version)

### ✅ **Connection Loss Detection**:
```
⚠️ Lost connection to MT4 server, reconnecting...
🔌 MT4 Disconnected. Retrying connection...
```

### ✅ **Automatic Reconnection**:
```
🔄 Attempting to connect to MT4... (attempt 1/3)
✅ Connected to MT4 server=23.106.253.235:443
✅ Logged into MT4 login=318 server=live
✅ Successfully connected and logged into MT4
📡 MT4 Pumping started
```

### ✅ **Retry Logic**:
```
❌ Failed to connect to MT4: connection failed
🔄 Attempting to connect to MT4... (attempt 2/3)
Waiting before retry delay=5s
```

## 🔍 **What to Look For**

### **Good Signs (Enhanced Version)**:
- ✅ Automatic retry attempts (up to 3 times)
- ✅ Exponential backoff delays
- ✅ Connection health monitoring
- ✅ No application restart required
- ✅ Graceful error handling
- ✅ Memory usage remains stable during reconnection

### **Red Flags (Old Version)**:
- ❌ Application crashes on disconnect
- ❌ No retry attempts
- ❌ Manual restart required
- ❌ Memory leaks during reconnection
- ❌ Connection not detected as lost

## 📈 **Performance During Reconnection**

Monitor these metrics during reconnection tests:

### **Memory Usage**:
```bash
# Run this in separate terminal during test
go run scripts/stress_monitor.go
```

### **Expected Results**:
- Memory should remain stable (~28-30 MB)
- No memory spikes during reconnection
- Goroutine count should not increase permanently
- Process should not restart

## 🎯 **Success Criteria**

### **Reconnection Test Passes If**:
1. ✅ Application detects connection loss within 30 seconds
2. ✅ Automatic reconnection attempts start immediately
3. ✅ Successful reconnection within 3 attempts (< 30 seconds)
4. ✅ No application restart required
5. ✅ Memory usage remains stable
6. ✅ Data pumping resumes after reconnection
7. ✅ No goroutine leaks

### **Memory Test Passes If**:
1. ✅ Memory growth < 10 MB over 30 minutes
2. ✅ No continuous memory increase
3. ✅ Memory returns to baseline after operations
4. ✅ GC effectively manages memory
5. ✅ No object retention issues

## 🚨 **Troubleshooting**

### **If Reconnection Fails**:
1. Check MT4 server credentials
2. Verify network connectivity
3. Check firewall settings
4. Review application logs
5. Verify retry configuration

### **If Memory Leaks Occur**:
1. Check goroutine count: `runtime.NumGoroutine()`
2. Review channel usage (ensure proper closing)
3. Verify object pool usage
4. Check for circular references
5. Monitor GC behavior

## 💡 **Test Recommendations**

### **For Production Testing**:
1. Run tests during low-traffic periods
2. Have rollback plan ready
3. Monitor for at least 1 hour
4. Test multiple disconnection scenarios
5. Document all observations

### **For Development Testing**:
1. Use shorter test intervals
2. Simulate various failure conditions
3. Test edge cases (multiple rapid disconnections)
4. Verify error handling paths
5. Test resource cleanup
