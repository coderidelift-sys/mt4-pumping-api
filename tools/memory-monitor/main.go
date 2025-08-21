package main

import (
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func main() {
	fmt.Println("🧪 MT4 Pumping API - Stress Test & Memory Monitor")
	fmt.Println("================================================")
	fmt.Println()

	processName := "mt4-pumping-api.exe"
	testDuration := 10 * time.Minute
	checkInterval := 10 * time.Second

	fmt.Printf("Process: %s\n", processName)
	fmt.Printf("Duration: %v\n", testDuration)
	fmt.Printf("Check Interval: %v\n", checkInterval)
	fmt.Println()

	startTime := time.Now()
	var baselineMemory int64
	var maxMemory int64
	var minMemory int64 = 999999999
	samples := []int64{}

	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()

	fmt.Printf("%-10s %-15s %-15s %-15s %-10s\n", "Time", "Memory (MB)", "Growth (MB)", "Peak (MB)", "Status")
	fmt.Println(strings.Repeat("-", 70))

	for {
		elapsed := time.Since(startTime)
		if elapsed >= testDuration {
			break
		}

		// Get process memory using wmic (more reliable than tasklist)
		cmd := exec.Command("wmic", "process", "where", fmt.Sprintf("name='%s'", processName), "get", "WorkingSetSize", "/value")
		output, err := cmd.Output()
		if err != nil {
			fmt.Printf("%-10s %-15s %-15s %-15s %-10s\n", 
				elapsed.Round(time.Second).String(), "N/A", "N/A", "N/A", "❌ ERROR")
			<-ticker.C
			continue
		}

		// Parse WMIC output
		re := regexp.MustCompile(`WorkingSetSize=(\d+)`)
		matches := re.FindAllStringSubmatch(string(output), -1)
		
		if len(matches) == 0 {
			fmt.Printf("%-10s %-15s %-15s %-15s %-10s\n", 
				elapsed.Round(time.Second).String(), "N/A", "N/A", "N/A", "❌ NOT FOUND")
			<-ticker.C
			continue
		}

		// Get memory in bytes and convert to MB
		memoryBytes, _ := strconv.ParseInt(matches[0][1], 10, 64)
		memoryMB := float64(memoryBytes) / 1024.0 / 1024.0

		// Set baseline on first reading
		if baselineMemory == 0 {
			baselineMemory = memoryBytes
		}

		// Track min/max
		if memoryBytes > maxMemory {
			maxMemory = memoryBytes
		}
		if memoryBytes < minMemory {
			minMemory = memoryBytes
		}

		// Calculate growth
		growthBytes := memoryBytes - baselineMemory
		growthMB := float64(growthBytes) / 1024.0 / 1024.0
		peakMB := float64(maxMemory) / 1024.0 / 1024.0

		// Store sample
		samples = append(samples, memoryBytes)

		// Determine status
		status := "✅ OK"
		if growthMB > 50 {
			status = "❌ LEAK"
		} else if growthMB > 20 {
			status = "⚠️ HIGH"
		}

		fmt.Printf("%-10s %-15.1f %-15.1f %-15.1f %-10s\n", 
			elapsed.Round(time.Second).String(), memoryMB, growthMB, peakMB, status)

		<-ticker.C
	}

	// Generate final report
	fmt.Println()
	fmt.Println("📋 STRESS TEST REPORT")
	fmt.Println("=====================")

	if len(samples) > 0 {
		baselineMB := float64(baselineMemory) / 1024.0 / 1024.0
		finalMemoryMB := float64(samples[len(samples)-1]) / 1024.0 / 1024.0
		peakMB := float64(maxMemory) / 1024.0 / 1024.0
		minMB := float64(minMemory) / 1024.0 / 1024.0
		growthMB := finalMemoryMB - baselineMB

		fmt.Printf("Test Duration: %v\n", testDuration)
		fmt.Printf("Samples Collected: %d\n", len(samples))
		fmt.Printf("Baseline Memory: %.1f MB\n", baselineMB)
		fmt.Printf("Final Memory: %.1f MB\n", finalMemoryMB)
		fmt.Printf("Peak Memory: %.1f MB\n", peakMB)
		fmt.Printf("Minimum Memory: %.1f MB\n", minMB)
		fmt.Printf("Total Growth: %.1f MB\n", growthMB)

		// Calculate average growth rate
		if len(samples) > 1 {
			avgGrowthPerSample := growthMB / float64(len(samples)-1)
			growthRatePerMinute := avgGrowthPerSample * (60.0 / checkInterval.Seconds())
			fmt.Printf("Growth Rate: %.2f MB/minute\n", growthRatePerMinute)
		}

		// Memory stability analysis
		fmt.Println()
		fmt.Println("🔍 ANALYSIS:")

		if growthMB > 100 {
			fmt.Println("❌ CRITICAL: Severe memory leak detected!")
			fmt.Println("   - Memory grew by more than 100MB")
			fmt.Println("   - Immediate investigation required")
		} else if growthMB > 50 {
			fmt.Println("⚠️  WARNING: Potential memory leak")
			fmt.Println("   - Memory grew by more than 50MB")
			fmt.Println("   - Monitor for continued growth")
		} else if growthMB > 10 {
			fmt.Println("⚠️  CAUTION: Moderate memory growth")
			fmt.Println("   - Memory grew by more than 10MB")
			fmt.Println("   - May be normal for long-running processes")
		} else {
			fmt.Println("✅ EXCELLENT: Memory usage is stable")
			fmt.Println("   - Memory growth is within acceptable limits")
		}

		// Stability check
		if len(samples) >= 10 {
			recent := samples[len(samples)-10:]
			var increasing int
			for i := 1; i < len(recent); i++ {
				if recent[i] > recent[i-1] {
					increasing++
				}
			}
			
			stabilityRate := float64(len(recent)-1-increasing) / float64(len(recent)-1) * 100
			fmt.Printf("\nMemory Stability: %.1f%% (last 10 samples)\n", stabilityRate)
			
			if stabilityRate < 50 {
				fmt.Println("⚠️  Memory usage is highly unstable")
			} else if stabilityRate < 80 {
				fmt.Println("⚠️  Memory usage shows some instability")
			} else {
				fmt.Println("✅ Memory usage is stable")
			}
		}

		fmt.Println()
		fmt.Println("💡 RECOMMENDATIONS:")
		
		if growthMB > 20 {
			fmt.Println("- Review goroutine management")
			fmt.Println("- Check for unclosed channels")
			fmt.Println("- Verify object pooling is working")
			fmt.Println("- Monitor GC behavior")
		}
		
		if peakMB > 500 {
			fmt.Println("- Consider reducing GOMEMLIMIT")
			fmt.Println("- Optimize batch sizes")
			fmt.Println("- Review worker pool configuration")
		}
		
		if growthMB <= 10 && peakMB < 200 {
			fmt.Println("✅ Current memory management is excellent!")
			fmt.Println("- No immediate optimizations needed")
		}

	} else {
		fmt.Println("❌ No data collected - process may not have been running")
	}

	fmt.Println()
	fmt.Println("🏁 Stress test completed!")
}
