package types

import "github.com/polymarket/go-order-utils/pkg/model"

// OrderType represents order time-in-force
type OrderType string

const (
	OrderTypeGTC OrderType = "GTC"
	OrderTypeFOK OrderType = "FOK"
	OrderTypeGTD OrderType = "GTD"
	OrderTypeFAK OrderType = "FAK"
)

// ApiCreds holds CLOB API credentials
type ApiCreds struct {
	APIKey       string `json:"apiKey"`
	APISecret    string `json:"secret"`
	APIPassphrase string `json:"passphrase"`
}

// ReadonlyApiKeyResponse is the response from creating a readonly API key
type ReadonlyApiKeyResponse struct {
	APIKey string `json:"apiKey"`
}

// RequestArgs holds request details for signing
type RequestArgs struct {
	Method         string
	RequestPath    string
	Body           interface{}
	SerializedBody string
}

// BookParams for batch book/price requests
type BookParams struct {
	TokenID string `json:"token_id"`
	Side    string `json:"side,omitempty"`
}

// OrderArgs for creating a limit order
type OrderArgs struct {
	TokenID     string  `json:"token_id"`
	Price       float64 `json:"price"`
	Size        float64 `json:"size"`
	Side        string  `json:"side"`
	FeeRateBps  int     `json:"fee_rate_bps,omitempty"`
	Nonce       int     `json:"nonce,omitempty"`
	Expiration  int     `json:"expiration,omitempty"`
	Taker       string  `json:"taker,omitempty"`
}

// MarketOrderArgs for creating a market order
type MarketOrderArgs struct {
	TokenID     string    `json:"token_id"`
	Amount      float64   `json:"amount"`
	Side        string    `json:"side"`
	Price       float64   `json:"price,omitempty"`
	FeeRateBps  int       `json:"fee_rate_bps,omitempty"`
	Nonce       int       `json:"nonce,omitempty"`
	Taker       string    `json:"taker,omitempty"`
	OrderType   OrderType `json:"order_type,omitempty"`
}

// TradeParams for filtering trades
type TradeParams struct {
	ID            string `json:"id,omitempty"`
	MakerAddress string `json:"maker_address,omitempty"`
	Market       string `json:"market,omitempty"`
	AssetID      string `json:"asset_id,omitempty"`
	Before       int64  `json:"before,omitempty"`
	After        int64  `json:"after,omitempty"`
}

// OpenOrderParams for filtering open orders
type OpenOrderParams struct {
	ID       string `json:"id,omitempty"`
	Market   string `json:"market,omitempty"`
	AssetID  string `json:"asset_id,omitempty"`
}

// DropNotificationParams for dropping notifications
type DropNotificationParams struct {
	IDs []string `json:"ids,omitempty"`
}

// OrderSummary is a single price level in the book
type OrderSummary struct {
	Price string `json:"price"`
	Size  string `json:"size"`
}

// OrderBookSummary is the full order book
type OrderBookSummary struct {
	Market         string         `json:"market"`
	AssetID        string         `json:"asset_id"`
	Timestamp      string         `json:"timestamp"`
	Bids           []OrderSummary `json:"bids"`
	Asks           []OrderSummary `json:"asks"`
	MinOrderSize   string         `json:"min_order_size,omitempty"`
	NegRisk        bool           `json:"neg_risk"`
	TickSize       string         `json:"tick_size,omitempty"`
	LastTradePrice string         `json:"last_trade_price,omitempty"`
	Hash           string         `json:"hash,omitempty"`
}

// AssetType for balance/allowance
type AssetType string

const (
	AssetTypeCollateral  AssetType = "COLLATERAL"
	AssetTypeConditional AssetType = "CONDITIONAL"
)

// BalanceAllowanceParams for balance/allowance requests
type BalanceAllowanceParams struct {
	AssetType     AssetType `json:"asset_type,omitempty"`
	TokenID       string    `json:"token_id,omitempty"`
	SignatureType int       `json:"signature_type,omitempty"` // -1 means use builder default
}

// OrderScoringParams for single order scoring check
type OrderScoringParams struct {
	OrderID string `json:"orderId"`
}

// OrdersScoringParams for batch order scoring check
type OrdersScoringParams struct {
	OrderIDs []string `json:"orderIds"`
}

// TickSize is the minimum price increment
type TickSize string

const (
	TickSize01   TickSize = "0.1"
	TickSize001  TickSize = "0.01"
	TickSize0001 TickSize = "0.001"
	TickSize00001 TickSize = "0.0001"
)

// CreateOrderOptions internal options when creating an order
type CreateOrderOptions struct {
	TickSize TickSize
	NegRisk  bool
}

// PartialCreateOrderOptions user-facing optional overrides
type PartialCreateOrderOptions struct {
	TickSize *TickSize
	NegRisk  *bool
}

// RoundConfig for price/size rounding per tick size
type RoundConfig struct {
	Price  int
	Size   int
	Amount int
}

// PostOrdersArgs for posting a single order in a batch (PostOrders)
type PostOrdersArgs struct {
	Order     *model.SignedOrder
	OrderType OrderType
	PostOnly  bool
}
