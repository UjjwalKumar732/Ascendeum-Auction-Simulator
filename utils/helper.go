package utils

import (
	"auction_simulator/models"
	"encoding/json"
	"fmt"
	"os"
)

// Min returns the smaller of a or b
func Min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// WriteAuctionResult writes AuctionResult to JSON file
func WriteAuctionResult(res models.AuctionResult) error {
	filename := fmt.Sprintf("output/auction_%03d.json", res.AuctionID)
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	return enc.Encode(res)
}
