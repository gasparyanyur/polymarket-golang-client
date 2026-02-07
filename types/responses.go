package types

import "encoding/json"

// PaginatedDataResponse is the common { data, next_cursor } shape for CLOB list endpoints.
type PaginatedDataResponse struct {
	Data       []json.RawMessage `json:"data"`
	NextCursor string            `json:"next_cursor"`
}

// ClobOrder is a CLOB API order (open order or trade order).
type ClobOrder struct {
	ID         string `json:"id"`
	Market     string `json:"market"`
	AssetID    string `json:"asset_id"`
	Side       string `json:"side"`
	Price      string `json:"price"`
	Size       string `json:"size"`
	Timestamp  string `json:"timestamp"`
	Expiration string `json:"expiration"`
	Maker      string `json:"maker"`
	Taker      string `json:"taker"`
	FeeRateBps string `json:"fee_rate_bps"`
}

// ClobTrade is a CLOB API trade.
type ClobTrade struct {
	ID           string `json:"id"`
	Market       string `json:"market"`
	AssetID      string `json:"asset_id"`
	Side         string `json:"side"`
	Price        string `json:"price"`
	Size         string `json:"size"`
	Timestamp    string `json:"timestamp"`
	MakerAddress string `json:"maker_address"`
	TakerAddress string `json:"taker_address"`
}

// TickSizeResponse from GET /minimum-tick-size.
type TickSizeResponse struct {
	MinimumTickSize string `json:"minimum_tick_size"`
}

// NegRiskResponse from GET /neg-risk.
type NegRiskResponse struct {
	NegRisk bool `json:"neg_risk"`
}

// FeeRateResponse from GET /fee-rate.
type FeeRateResponse struct {
	BaseFee float64 `json:"base_fee"`
}

// HealthResponse from GET / (health check).
type HealthResponse struct {
	Status string `json:"status,omitempty"`
}

// ServerTimeResponse from GET /time.
type ServerTimeResponse struct {
	Timestamp string `json:"timestamp,omitempty"`
}

// MidpointRequest body for POST /midpoint.
type MidpointRequest struct {
	TokenID string `json:"token_id"`
}

// PriceRequest body for POST /prices.
type PriceRequest struct {
	TokenID string `json:"token_id"`
	Side    string `json:"side,omitempty"`
}

// BookRequest body for POST /order-books.
type BookRequest struct {
	TokenID string `json:"token_id"`
}

// CancelBody for DELETE /order.
type CancelBody struct {
	OrderID string `json:"orderID"`
}

// CancelMarketBody for DELETE /cancel-market-orders.
type CancelMarketBody struct {
	Market  string `json:"market"`
	AssetID string `json:"asset_id"`
}

// HeartbeatBody for POST /heartbeat.
type HeartbeatBody struct {
	HeartbeatID *string `json:"heartbeat_id"`
}
