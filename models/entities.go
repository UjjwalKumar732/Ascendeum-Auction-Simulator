package models

import "time"

type Attribute struct {
	Key   string  `json:"key"`
	Value float64 `json:"value"`
}

type Bid struct {
	BidderID  int       `json:"bidderId"`
	Amount    float64   `json:"amount"`
	Timestamp time.Time `json:"timestamp"`
}

type AuctionResult struct {
	AuctionID  int         `json:"auctionId"`
	Attributes []Attribute `json:"attributes"`
	Winner     *Bid        `json:"winner,omitempty"`
	NumBids    int         `json:"numBids"`
	StartTime  time.Time   `json:"startTime"`
	EndTime    time.Time   `json:"endTime"`
	TimeoutMS  int         `json:"timeoutMs"`
	AllBids    []Bid       `json:"allBids"`
}
