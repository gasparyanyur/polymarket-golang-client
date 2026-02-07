package utils

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"math"
	"strconv"

	"github.com/gasparyanyur/polymarket-golang-client/types"
)

// OrderbookHashPayload is the struct used for SHA1 hashing (matches server format)
type OrderbookHashPayload struct {
	Market         string               `json:"market"`
	AssetID        string               `json:"asset_id"`
	Timestamp      string               `json:"timestamp"`
	Hash           string               `json:"hash"`
	Bids           []types.OrderSummary `json:"bids"`
	Asks           []types.OrderSummary `json:"asks"`
	MinOrderSize   string               `json:"min_order_size"`
	TickSize       string               `json:"tick_size"`
	NegRisk        bool                 `json:"neg_risk"`
	LastTradePrice string               `json:"last_trade_price"`
}

// GenerateOrderbookSummaryHash computes server-compatible SHA1 hash of orderbook (hash field set to "" while hashing)
func GenerateOrderbookSummaryHash(ob *types.OrderBookSummary) string {
	payload := OrderbookHashPayload{
		Market:         ob.Market,
		AssetID:        ob.AssetID,
		Timestamp:      ob.Timestamp,
		Hash:           "",
		Bids:           ob.Bids,
		Asks:           ob.Asks,
		MinOrderSize:   ob.MinOrderSize,
		TickSize:       ob.TickSize,
		NegRisk:        ob.NegRisk,
		LastTradePrice: ob.LastTradePrice,
	}
	serialized, _ := json.Marshal(payload)
	h := sha1.Sum(serialized)
	ob.Hash = hex.EncodeToString(h[:])
	return ob.Hash
}

// IsTickSizeSmaller returns true if a < b (as float)
func IsTickSizeSmaller(a, b types.TickSize) bool {
	af, _ := strconv.ParseFloat(string(a), 64)
	bf, _ := strconv.ParseFloat(string(b), 64)
	return af < bf
}

// PriceValid returns true if price is within [tick_size, 1 - tick_size]
func PriceValid(price float64, tickSize types.TickSize) bool {
	ts, _ := strconv.ParseFloat(string(tickSize), 64)
	return price >= ts && price <= 1-ts
}

// RoundDown rounds x down to sigDigits decimal places
func RoundDown(x float64, sigDigits int) float64 {
	if sigDigits <= 0 {
		return math.Floor(x)
	}
	factor := math.Pow(10, float64(sigDigits))
	return math.Floor(x*factor) / factor
}

// RoundNormal rounds x to sigDigits decimal places
func RoundNormal(x float64, sigDigits int) float64 {
	if sigDigits <= 0 {
		return math.Round(x)
	}
	factor := math.Pow(10, float64(sigDigits))
	return math.Round(x*factor) / factor
}

// RoundUp rounds x up to sigDigits decimal places
func RoundUp(x float64, sigDigits int) float64 {
	if sigDigits <= 0 {
		return math.Ceil(x)
	}
	factor := math.Pow(10, float64(sigDigits))
	return math.Ceil(x*factor) / factor
}

// ToTokenDecimals converts a 0..1 float to 6-decimal integer (e.g. 0.5 -> 500000)
func ToTokenDecimals(x float64) int64 {
	f := x * 1e6
	return int64(math.Round(f))
}

// DecimalPlaces returns the number of decimal places in x
func DecimalPlaces(x float64) int {
	s := strconv.FormatFloat(x, 'f', -1, 64)
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == '.' {
			return len(s) - i - 1
		}
	}
	return 0
}
