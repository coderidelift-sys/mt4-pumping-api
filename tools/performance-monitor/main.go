package main

import (
	"context"
	"fmt"
	"log"
	"runtime"
	"time"
)

// PerformanceMonitor monitors application performance
type PerformanceMonitor struct {
	startTime    time.Time
	lastMemStats runtime.MemStats
	memSamples   []MemSample
	maxSamples   int
}

// MemSample represents a memory usage sample
type MemSample struct {
	Timestamp    time.Time
	AllocMB      uint64
	TotalAllocMB uint64
	SysMB        uint64
	NumGC        uint32
	Goroutines   int
}

// NewPerformanceMonitor creates a new performance monitor
func NewPerformanceMonitor(maxSamples int) *PerformanceMonitor {
	return &PerformanceMonitor{
		startTime:  time.Now(),
		maxSamples: maxSamples,
		memSamples: make([]MemSample, 0, maxSamples),
	}
}

// Start starts the performance monitoring
func (pm *PerformanceMonitor) Start(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	log.Println("🔍 Performance monitoring started...")

	for {
		select {
		case <-ctx.Done():
			log.Println("🛑 Performance monitoring stopped")
			return
		case <-ticker.C:
			pm.collectSample()
			pm.printCurrentStats()
			pm.checkForMemoryLeaks()
		}
	}
}

// collectSample collects a memory usage sample
func (pm *PerformanceMonitor) collectSample() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	sample := MemSample{
		Timestamp:    time.Now(),
		AllocMB:      m.Alloc / 1024 / 1024,
		TotalAllocMB: m.TotalAlloc / 1024 / 1024,
		SysMB:        m.Sys / 1024 / 1024,
		NumGC:        m.NumGC,
		Goroutines:   runtime.NumGoroutine(),
	}

	// Add sample to slice
	if len(pm.memSamples) >= pm.maxSamples {
		// Remove oldest sample
		pm.memSamples = pm.memSamples[1:]
	}
	pm.memSamples = append(pm.memSamples, sample)
}

// printCurrentStats prints current performance statistics
func (pm *PerformanceMonitor) printCurrentStats() {
	if len(pm.memSamples) == 0 {
		return
	}

	latest := pm.memSamples[len(pm.memSamples)-1]
	uptime := time.Since(pm.startTime)

	fmt.Printf("\n📊 Performance Stats (Uptime: %v)\n", uptime.Round(time.Second))
	fmt.Printf("├─ Memory: %d MB allocated, %d MB total, %d MB system\n",
		latest.AllocMB, latest.TotalAllocMB, latest.SysMB)
	fmt.Printf("├─ GC: %d collections\n", latest.NumGC)
	fmt.Printf("├─ Goroutines: %d\n", latest.Goroutines)

	if len(pm.memSamples) > 1 {
		prev := pm.memSamples[len(pm.memSamples)-2]
		allocDiff := int64(latest.AllocMB) - int64(prev.AllocMB)
		goroutineDiff := latest.Goroutines - prev.Goroutines

		fmt.Printf("├─ Memory Δ: %+d MB\n", allocDiff)
		fmt.Printf("└─ Goroutines Δ: %+d\n", goroutineDiff)
	}
}

// checkForMemoryLeaks detects potential memory leaks
func (pm *PerformanceMonitor) checkForMemoryLeaks() {
	if len(pm.memSamples) < 10 {
		return
	}

	// Check if memory is consistently increasing
	recent := pm.memSamples[len(pm.memSamples)-5:]
	increasing := 0

	for i := 1; i < len(recent); i++ {
		if recent[i].AllocMB > recent[i-1].AllocMB {
			increasing++
		}
	}

	// If memory increased in 80% of recent samples
	if float64(increasing)/float64(len(recent)-1) > 0.8 {
		latest := recent[len(recent)-1]
		first := recent[0]
		growth := latest.AllocMB - first.AllocMB

		if growth > 10 { // More than 10MB growth
			fmt.Printf("\n⚠️  POTENTIAL MEMORY LEAK DETECTED!\n")
			fmt.Printf("   Memory grew by %d MB in last %v\n", growth,
				latest.Timestamp.Sub(first.Timestamp).Round(time.Second))
		}
	}

	// Check for goroutine leaks
	if len(pm.memSamples) > 1 {
		latest := pm.memSamples[len(pm.memSamples)-1]
		if latest.Goroutines > 100 { // More than 100 goroutines
			fmt.Printf("\n⚠️  HIGH GOROUTINE COUNT: %d goroutines\n", latest.Goroutines)
		}
	}
}

// GenerateReport generates a performance report
func (pm *PerformanceMonitor) GenerateReport() {
	if len(pm.memSamples) == 0 {
		log.Println("No performance data available")
		return
	}

	fmt.Printf("\n📋 PERFORMANCE REPORT\n")
	fmt.Printf("====================\n")

	uptime := time.Since(pm.startTime)
	first := pm.memSamples[0]
	latest := pm.memSamples[len(pm.memSamples)-1]

	fmt.Printf("Uptime: %v\n", uptime.Round(time.Second))
	fmt.Printf("Samples collected: %d\n", len(pm.memSamples))

	fmt.Printf("\nMemory Usage:\n")
	fmt.Printf("├─ Initial: %d MB\n", first.AllocMB)
	fmt.Printf("├─ Final: %d MB\n", latest.AllocMB)
	fmt.Printf("├─ Growth: %+d MB\n", int64(latest.AllocMB)-int64(first.AllocMB))
	fmt.Printf("└─ Peak System: %d MB\n", pm.getPeakMemory())

	fmt.Printf("\nGarbage Collection:\n")
	fmt.Printf("├─ Initial: %d collections\n", first.NumGC)
	fmt.Printf("├─ Final: %d collections\n", latest.NumGC)
	fmt.Printf("└─ Total: %d collections\n", latest.NumGC-first.NumGC)

	fmt.Printf("\nGoroutines:\n")
	fmt.Printf("├─ Initial: %d\n", first.Goroutines)
	fmt.Printf("├─ Final: %d\n", latest.Goroutines)
	fmt.Printf("├─ Peak: %d\n", pm.getPeakGoroutines())
	fmt.Printf("└─ Growth: %+d\n", latest.Goroutines-first.Goroutines)
}

// getPeakMemory returns the peak memory usage
func (pm *PerformanceMonitor) getPeakMemory() uint64 {
	var peak uint64
	for _, sample := range pm.memSamples {
		if sample.SysMB > peak {
			peak = sample.SysMB
		}
	}
	return peak
}

// getPeakGoroutines returns the peak goroutine count
func (pm *PerformanceMonitor) getPeakGoroutines() int {
	var peak int
	for _, sample := range pm.memSamples {
		if sample.Goroutines > peak {
			peak = sample.Goroutines
		}
	}
	return peak
}

func main() {
	fmt.Println("🧪 MT4 Pumping API - Performance Test Tool")
	fmt.Println("This tool should be run alongside the main application")
	fmt.Println("Press Ctrl+C to stop and generate report")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	monitor := NewPerformanceMonitor(1000) // Store last 1000 samples

	// Handle graceful shutdown
	go func() {
		// Simulate running for demo - in real use, this would run indefinitely
		time.Sleep(2 * time.Minute)
		cancel()
	}()

	monitor.Start(ctx)
	monitor.GenerateReport()
}
