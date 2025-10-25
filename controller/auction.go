package controller

import (
	"auction_simulator/models"
	"context"
	"fmt"
	"math/rand"
	"sync"
	"sync/atomic"
	"time"
)

// RunAuction runs a single auction, returns AuctionResult.
// Uses context.WithTimeout to stop accepting bids after timeout.
func RunAuction(auctionID int, timeoutMS int, totalBids *uint64) models.AuctionResult {
	// Generate 20 attributes
	attrs := make([]models.Attribute, 0, models.NumAttributes)
	for i := 0; i < models.NumAttributes; i++ {
		attrs = append(attrs, models.Attribute{
			Key:   fmt.Sprintf("attr_%02d", i+1),
			Value: rand.Float64() * 100.0,
		})
	}

	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutMS)*time.Millisecond)
	defer cancel()

	// Channel to collect bids (buffered to avoid blocking)
	bidCh := make(chan models.Bid, models.NumBidders)

	// Launch bidder goroutines
	var bidderWg sync.WaitGroup
	bidderWg.Add(models.NumBidders)
	for b := 1; b <= models.NumBidders; b++ {
		bidderID := b
		go func(id int) {
			defer bidderWg.Done()
			// Decide whether to respond; not all must respond.
			respondProb := 0.7 // 70% chance to respond;
			if rand.Float64() > respondProb {
				// doesn't respond
				return
			}

			// Random delay before responding (simulate thinking/latency)
			delay := time.Duration(rand.Intn(models.MaxBidderDelayMS)) * time.Millisecond

			select {
			case <-ctx.Done():
				// auction closed before responding
				return
			case <-time.After(delay):
				// Proceed to create bid; but re-check deadline before sending
			}

			select {
			case <-ctx.Done():
				// auction closed
				return
			default:
				// Generate bid amount based on attributes and random factor
				amount := generateBidAmount(id, attrs)
				b := models.Bid{
					BidderID:  id,
					Amount:    amount,
					Timestamp: time.Now(),
				}
				// Non-blocking send (bidCh is buffered)
				select {
				case bidCh <- b:
					atomic.AddUint64(totalBids, 1)
				case <-ctx.Done():
					// auction closed
					return
				}
			}
		}(bidderID)
	}

	// Wait for bidders to finish or timeout
	// We'll spawn a goroutine to wait for bidderWg, then close bidCh
	done := make(chan struct{})
	go func() {
		bidderWg.Wait()
		close(done)
	}()

	// Collect bids until context done and bidders finished
	var allBids []models.Bid
collectLoop:
	for {
		select {
		case b := <-bidCh:
			allBids = append(allBids, b)
		case <-done:
			// no more bidder goroutines; drain remaining bids
			for {
				select {
				case b := <-bidCh:
					allBids = append(allBids, b)
				default:
					break collectLoop
				}
			}
		case <-ctx.Done():
			// auction timeout reached; drain remaining bids that may be in channel
			for {
				select {
				case b := <-bidCh:
					allBids = append(allBids, b)
				default:
					break collectLoop
				}
			}
		}
	}

	// Determine winner: highest amount (if any)
	var winner *models.Bid
	for i := range allBids {
		if winner == nil || allBids[i].Amount > winner.Amount {
			// copy to avoid referencing slice element later
			c := allBids[i]
			winner = &c
		}
	}

	end := time.Now()

	result := models.AuctionResult{
		AuctionID:  auctionID,
		Attributes: attrs,
		Winner:     winner,
		NumBids:    len(allBids),
		StartTime:  start,
		EndTime:    end,
		TimeoutMS:  timeoutMS,
		AllBids:    allBids,
	}
	return result
}

// generateBidAmount creates a bid amount based on bidder id and auction attributes.
// For simplicity we use a random function influenced by bidder id and attributes.
func generateBidAmount(bidderID int, attrs []models.Attribute) float64 {
	// base from attributes: sum of a few attribute values normalized
	var sum float64
	for i := 0; i < len(attrs) && i < 5; i++ {
		sum += attrs[i].Value
	}
	avg := sum / float64(min(len(attrs), 5))
	// bidder personality factor
	factor := 0.5 + rand.Float64()*1.5 // 0.5 - 2.0
	// slight bias by bidderID to add variety
	bias := float64(bidderID%10) * 0.1
	return (avg*factor + bias) * (1.0 + rand.Float64()*0.2)
}
