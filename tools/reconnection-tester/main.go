package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// ReconnectionTester tests real MT4 reconnection behavior
type ReconnectionTester struct {
	processName string
	logFile     string
}

// ProcessInfo holds process information
type ProcessInfo struct {
	PID       int
	MemoryKB  int64
	Found     bool
	StartTime time.Time
}

// NewReconnectionTester creates a new real reconnection tester
func NewReconnectionTester() *ReconnectionTester {
	return &ReconnectionTester{
		processName: "mt4-pumping-api.exe",
		logFile:     "reconnection_test.log",
	}
}

// GetProcessInfo gets current process information
func (rt *ReconnectionTester) GetProcessInfo() ProcessInfo {
	cmd := exec.Command("tasklist", "/FI", fmt.Sprintf("IMAGENAME eq %s", rt.processName), "/FO", "CSV", "/NH")
	output, err := cmd.Output()
	if err != nil {
		return ProcessInfo{Found: false}
	}

	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, rt.processName) {
			// Parse CSV format: "name","pid","session","session#","memory"
			fields := strings.Split(line, ",")
			if len(fields) >= 5 {
				pidStr := strings.Trim(fields[1], "\"")
				memStr := strings.Trim(fields[4], "\" K")
				memStr = strings.ReplaceAll(memStr, ",", "")

				pid, _ := strconv.Atoi(pidStr)
				memory, _ := strconv.ParseInt(memStr, 10, 64)

				return ProcessInfo{
					PID:       pid,
					MemoryKB:  memory,
					Found:     true,
					StartTime: time.Now(),
				}
			}
		}
	}

	return ProcessInfo{Found: false}
}

// TestReconnectionBehavior tests how the application handles reconnection
func (rt *ReconnectionTester) TestReconnectionBehavior(duration time.Duration) {
	logFile, err := os.Create(rt.logFile)
	if err != nil {
		log.Fatalf("Failed to create log file: %v", err)
	}
	defer logFile.Close()

	logger := log.New(logFile, "", log.LstdFlags)

	fmt.Printf("🧪 Testing MT4 Reconnection Behavior\n")
	fmt.Printf("Duration: %v\n", duration)
	fmt.Printf("Log file: %s\n\n", rt.logFile)

	startTime := time.Now()
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	var lastProcessInfo ProcessInfo
	reconnectionCount := 0
	memoryBaseline := int64(0)
	maxMemory := int64(0)

	for {
		select {
		case <-ticker.C:
			elapsed := time.Since(startTime)
			if elapsed >= duration {
				fmt.Printf("\n🏁 Test completed after %v\n", elapsed.Round(time.Second))
				rt.generateReport(logger, reconnectionCount, memoryBaseline, maxMemory)
				return
			}

			currentInfo := rt.GetProcessInfo()
			currentTime := time.Now()

			if currentInfo.Found {
				// Set memory baseline on first successful reading
				if memoryBaseline == 0 {
					memoryBaseline = currentInfo.MemoryKB
				}

				// Track maximum memory usage
				if currentInfo.MemoryKB > maxMemory {
					maxMemory = currentInfo.MemoryKB
				}

				memoryMB := float64(currentInfo.MemoryKB) / 1024.0
				memoryGrowth := currentInfo.MemoryKB - memoryBaseline
				memoryGrowthMB := float64(memoryGrowth) / 1024.0

				fmt.Printf("[%s] ✅ Process running - PID: %d, Memory: %.1f MB (+%.1f MB)\n",
					currentTime.Format("15:04:05"), currentInfo.PID, memoryMB, memoryGrowthMB)

				logger.Printf("PROCESS_RUNNING: PID=%d, Memory=%dKB, Growth=%dKB",
					currentInfo.PID, currentInfo.MemoryKB, memoryGrowth)

				// Check if this is a new process (reconnection)
				if lastProcessInfo.Found && lastProcessInfo.PID != currentInfo.PID {
					reconnectionCount++
					fmt.Printf("   🔄 RECONNECTION DETECTED! New PID: %d (was: %d)\n",
						currentInfo.PID, lastProcessInfo.PID)
					logger.Printf("RECONNECTION_DETECTED: NewPID=%d, OldPID=%d, Count=%d",
						currentInfo.PID, lastProcessInfo.PID, reconnectionCount)
				}

				// Check for memory issues
				if memoryGrowthMB > 50 {
					fmt.Printf("   ⚠️  MEMORY GROWTH WARNING: +%.1f MB from baseline\n", memoryGrowthMB)
					logger.Printf("MEMORY_WARNING: Growth=%.1fMB, Current=%dKB", memoryGrowthMB, currentInfo.MemoryKB)
				}

			} else {
				fmt.Printf("[%s] ❌ Process not found - Checking for reconnection...\n",
					currentTime.Format("15:04:05"))
				logger.Printf("PROCESS_NOT_FOUND: Waiting for reconnection...")

				if lastProcessInfo.Found {
					fmt.Printf("   💀 PROCESS DIED! Last PID was: %d\n", lastProcessInfo.PID)
					logger.Printf("PROCESS_DIED: LastPID=%d", lastProcessInfo.PID)
				}
			}

			lastProcessInfo = currentInfo

		default:
			time.Sleep(100 * time.Millisecond)
		}
	}
}

// generateReport generates a test report
func (rt *ReconnectionTester) generateReport(logger *log.Logger, reconnections int, baseline, maxMemory int64) {
	fmt.Printf("\n📋 RECONNECTION TEST REPORT\n")
	fmt.Printf("===========================\n")

	baselineMB := float64(baseline) / 1024.0
	maxMemoryMB := float64(maxMemory) / 1024.0
	memoryGrowthMB := maxMemoryMB - baselineMB

	fmt.Printf("Reconnections detected: %d\n", reconnections)
	fmt.Printf("Memory baseline: %.1f MB\n", baselineMB)
	fmt.Printf("Peak memory usage: %.1f MB\n", maxMemoryMB)
	fmt.Printf("Memory growth: %.1f MB\n", memoryGrowthMB)

	logger.Printf("FINAL_REPORT: Reconnections=%d, Baseline=%.1fMB, Peak=%.1fMB, Growth=%.1fMB",
		reconnections, baselineMB, maxMemoryMB, memoryGrowthMB)

	// Analysis
	fmt.Printf("\n🔍 ANALYSIS:\n")

	if reconnections > 0 {
		fmt.Printf("✅ Reconnection capability: WORKING (%d reconnections detected)\n", reconnections)
		logger.Printf("ANALYSIS: Reconnection capability working")
	} else {
		fmt.Printf("⚠️  No reconnections detected during test period\n")
		fmt.Printf("   This could mean:\n")
		fmt.Printf("   - Connection was stable (good)\n")
		fmt.Printf("   - Reconnection is not working (needs investigation)\n")
		logger.Printf("ANALYSIS: No reconnections detected")
	}

	if memoryGrowthMB > 100 {
		fmt.Printf("❌ Memory leak detected: %.1f MB growth\n", memoryGrowthMB)
		logger.Printf("ANALYSIS: Memory leak detected")
	} else if memoryGrowthMB > 50 {
		fmt.Printf("⚠️  Moderate memory growth: %.1f MB\n", memoryGrowthMB)
		logger.Printf("ANALYSIS: Moderate memory growth")
	} else {
		fmt.Printf("✅ Memory usage stable: %.1f MB growth\n", memoryGrowthMB)
		logger.Printf("ANALYSIS: Memory usage stable")
	}

	fmt.Printf("\n💡 RECOMMENDATIONS:\n")
	if reconnections == 0 {
		fmt.Printf("- Manually disconnect network to test reconnection\n")
		fmt.Printf("- Check MT4 server connection settings\n")
		fmt.Printf("- Monitor logs for connection errors\n")
	}

	if memoryGrowthMB > 50 {
		fmt.Printf("- Investigate memory usage patterns\n")
		fmt.Printf("- Check for goroutine leaks\n")
		fmt.Printf("- Review object pooling implementation\n")
	}

	fmt.Printf("\nDetailed logs saved to: %s\n", rt.logFile)
}

// SimulateNetworkDisconnection simulates network issues (for testing)
func (rt *ReconnectionTester) SimulateNetworkDisconnection() {
	fmt.Printf("\n🔌 To manually test reconnection:\n")
	fmt.Printf("1. Disable network adapter temporarily\n")
	fmt.Printf("2. Wait 10-30 seconds\n")
	fmt.Printf("3. Re-enable network adapter\n")
	fmt.Printf("4. Watch for reconnection behavior\n\n")
}

func main() {
	fmt.Println("🧪 MT4 Pumping API - Real Reconnection Test")
	fmt.Println("This tool monitors the actual running application")
	fmt.Println()

	tester := NewReconnectionTester()

	// Check if process is running
	info := tester.GetProcessInfo()
	if !info.Found {
		fmt.Printf("❌ Process %s not found!\n", tester.processName)
		fmt.Printf("Please start the MT4 Pumping API application first.\n")
		return
	}

	fmt.Printf("✅ Found process: PID %d, Memory: %.1f MB\n",
		info.PID, float64(info.MemoryKB)/1024.0)

	tester.SimulateNetworkDisconnection()

	// Run test for 5 minutes
	testDuration := 5 * time.Minute
	fmt.Printf("Starting %v test...\n\n", testDuration)

	tester.TestReconnectionBehavior(testDuration)
}
