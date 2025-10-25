package main

import (
	"auction_simulator/controller"
	"auction_simulator/models"
	"auction_simulator/utils"
	"encoding/json"
	"flag"
	"log"
	"math/rand"
	"os"
	"runtime"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	// Flags for resource standardization
	vcpu := flag.Int("vcpu", runtime.NumCPU(), "Number of vCPUs to use")
	memMB := flag.Int("mem", 0, "Memory limit MB")
	auctionTimeoutMS := flag.Int("timeout", models.DefaultAuctionTimeoutMS, "Auction timeout in ms")
	flag.Parse()

	// CPU limit
	prev := runtime.GOMAXPROCS(*vcpu)
	log.Printf("Set GOMAXPROCS to %d (previous %d)\n", *vcpu, prev)

	// Memory limit
	if *memMB > 0 {
		old := debug.SetMemoryLimit(int64(*memMB) * 1024 * 1024)
		log.Printf("Memory limit %d MB, previous %d bytes\n", *memMB, old)
	}

	// Ensure output dir
	if err := os.MkdirAll("output", 0755); err != nil {
		log.Fatalf("failed to create output dir: %v", err)
	}

	rand.Seed(time.Now().UnixNano())

	var wg sync.WaitGroup
	wg.Add(models.ConcurrentAuctions)

	// Channel to collect finished auction IDs
	doneCh := make(chan int, models.ConcurrentAuctions)

	// For measuring start-of-first-auction and end-of-last-auction
	start := time.Now()
	log.Printf("Starting %d concurrent auctions. Timeout=%dms\n", models.ConcurrentAuctions, *auctionTimeoutMS)

	// Optional counters for diagnostics
	var totalBids uint64

	for a := 1; a <= models.ConcurrentAuctions; a++ {
		auctionID := a
		go func(id int) {
			defer wg.Done()
			res := controller.RunAuction(id, *auctionTimeoutMS, &totalBids)
			if err := utils.WriteAuctionResult(res); err != nil {
				log.Printf("auction %d: write failed: %v", id, err)
			}
			doneCh <- id
		}(auctionID)
	}

	// Wait for all auctions to finish
	wg.Wait()
	close(doneCh)
	
	end := time.Now()
	duration := end.Sub(start)

	log.Printf("All auctions finished. Duration: %s, total bids: %d\n", duration, atomic.LoadUint64(&totalBids))

	// summary file
	summary := map[string]interface{}{
		"start":     start.Format(time.RFC3339Nano),
		"end":       end.Format(time.RFC3339Nano),
		"duration":  duration.String(),
		"vcpu":      *vcpu,
		"memMB":     *memMB,
		"totalBids": atomic.LoadUint64(&totalBids),
	}
	f, err := os.Create("output/summary.json")
	if err == nil {
		enc := json.NewEncoder(f)
		enc.SetIndent("", "  ")
		_ = enc.Encode(summary)
		_ = f.Close()
	} else {
		log.Printf("failed to write summary: %v", err)
	}

	log.Printf("Done. Check ./output for per-auction JSON files.")
}
