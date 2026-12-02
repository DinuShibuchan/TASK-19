package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"sync/atomic"
	"time"
)

// processFile simulates processing a single file by sleeping for a short duration
// and printing start and completion messages.
func processFile(fileName string) {
	fmt.Printf("[START] Processing file: %s\n", fileName)

	// Simulate variable file processing time (200ms - 800ms)
	duration := time.Duration(200+rand.IntN(600)) * time.Millisecond
	time.Sleep(duration)

	fmt.Printf("[DONE]  Completed file: %s (took %v)\n", fileName, duration)
}

func main() {
	files := []string{
		"report_2026.pdf",
		"transactions.csv",
		"user_profiles.json",
		"inventory_backup.sql",
		"analytics_log.txt",
		"invoice_001.pdf",
		"product_catalog.xml",
		"audit_trail.log",
		"monthly_summary.xlsx",
		"system_config.yaml",
		"customer_feedback.csv",
		"archive_bundle.zip",
	}

	var wg sync.WaitGroup
	var processedCount atomic.Int64

	fmt.Printf("Starting concurrent processing of %d files...\n\n", len(files))

	for _, file := range files {
		wg.Add(1)
		go func(fileName string) {
			defer wg.Done()
			processFile(fileName)
			processedCount.Add(1)
		}(file)
	}

	wg.Wait()

	fmt.Printf("\nAll files processed. Total number of files processed: %d\n", processedCount.Load())
}
