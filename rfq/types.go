package rfq

// RfqUserRequest simplified input for creating an RFQ request
type RfqUserRequest struct {
	TokenID string  `json:"token_id"`
	Price   float64 `json:"price"`
	Side    string  `json:"side"`
	Size    float64 `json:"size"`
}

// RfqUserQuote simplified input for creating an RFQ quote
type RfqUserQuote struct {
	RequestID string  `json:"request_id"`
	TokenID   string  `json:"token_id"`
	Price     float64 `json:"price"`
	Side      string  `json:"side"`
	Size      float64 `json:"size"`
}

// CancelRfqRequestParams params to cancel an RFQ request
type CancelRfqRequestParams struct {
	RequestID string `json:"requestId"`
}

// CancelRfqQuoteParams params to cancel an RFQ quote
type CancelRfqQuoteParams struct {
	QuoteID string `json:"quoteId"`
}

// AcceptQuoteParams params for requester to accept a quote
type AcceptQuoteParams struct {
	RequestID  string `json:"request_id"`
	QuoteID    string `json:"quote_id"`
	Expiration int    `json:"expiration"`
}

// ApproveOrderParams params for quoter to approve an order
type ApproveOrderParams struct {
	RequestID  string `json:"request_id"`
	QuoteID    string `json:"quote_id"`
	Expiration int    `json:"expiration"`
}

// GetRfqRequestsParams query params for listing RFQ requests
type GetRfqRequestsParams struct {
	RequestIDs   []string  `json:"request_ids,omitempty"`
	State        string    `json:"state,omitempty"`
	Markets      []string  `json:"markets,omitempty"`
	SizeMin      *float64  `json:"size_min,omitempty"`
	SizeMax      *float64  `json:"size_max,omitempty"`
	SizeUsdcMin  *float64  `json:"size_usdc_min,omitempty"`
	SizeUsdcMax  *float64  `json:"size_usdc_max,omitempty"`
	PriceMin     *float64  `json:"price_min,omitempty"`
	PriceMax     *float64  `json:"price_max,omitempty"`
	SortBy       string    `json:"sort_by,omitempty"`
	SortDir      string    `json:"sort_dir,omitempty"`
	Limit        *int      `json:"limit,omitempty"`
	Offset       string    `json:"offset,omitempty"`
}

// GetRfqQuotesParams query params for listing RFQ quotes
type GetRfqQuotesParams struct {
	QuoteIDs     []string  `json:"quote_ids,omitempty"`
	RequestIDs   []string  `json:"request_ids,omitempty"`
	State        string    `json:"state,omitempty"`
	Markets      []string  `json:"markets,omitempty"`
	SizeMin      *float64  `json:"size_min,omitempty"`
	SizeMax      *float64  `json:"size_max,omitempty"`
	SizeUsdcMin  *float64  `json:"size_usdc_min,omitempty"`
	SizeUsdcMax  *float64  `json:"size_usdc_max,omitempty"`
	PriceMin     *float64  `json:"price_min,omitempty"`
	PriceMax     *float64  `json:"price_max,omitempty"`
	SortBy       string    `json:"sort_by,omitempty"`
	SortDir      string    `json:"sort_dir,omitempty"`
	Limit        *int      `json:"limit,omitempty"`
	Offset       string    `json:"offset,omitempty"`
}

// GetRfqBestQuoteParams params for getting best quote
type GetRfqBestQuoteParams struct {
	RequestID string `json:"request_id,omitempty"`
}

// CreateRfqRequestPayload body for POST create RFQ request
type CreateRfqRequestPayload struct {
	AssetIn   string `json:"assetIn"`
	AssetOut  string `json:"assetOut"`
	AmountIn  string `json:"amountIn"`
	AmountOut string `json:"amountOut"`
	UserType  int    `json:"userType"`
}

// CreateRfqQuotePayload body for POST create RFQ quote
type CreateRfqQuotePayload struct {
	RequestID string `json:"requestId"`
	AssetIn   string `json:"assetIn"`
	AssetOut  string `json:"assetOut"`
	AmountIn  string `json:"amountIn"`
	AmountOut string `json:"amountOut"`
	UserType  int    `json:"userType"`
}

// RfqQuote is a quote from the API (for Accept/Approve)
type RfqQuote struct {
	Token      string  `json:"token"`
	Side       string  `json:"side"`
	Price      float64 `json:"price"`
	SizeIn     float64 `json:"sizeIn"`
	SizeOut    float64 `json:"sizeOut"`
	MatchType  string  `json:"matchType"`
	Complement string  `json:"complement"`
}

// AcceptRfqPayload body for POST accept RFQ quote
type AcceptRfqPayload struct {
	RequestID     string `json:"requestId"`
	QuoteID       string `json:"quoteId"`
	Owner         string `json:"owner"`
	Salt          string `json:"salt"`
	Maker         string `json:"maker"`
	Signer        string `json:"signer"`
	Taker         string `json:"taker"`
	TokenID       string `json:"tokenId"`
	MakerAmount   string `json:"makerAmount"`
	TakerAmount   string `json:"takerAmount"`
	Expiration    string `json:"expiration"`
	Nonce         string `json:"nonce"`
	FeeRateBps    string `json:"feeRateBps"`
	Side          string `json:"side"`
	SignatureType int    `json:"signatureType"`
	Signature     string `json:"signature"`
}

// ApproveRfqPayload same as AcceptRfqPayload for POST approve RFQ quote
type ApproveRfqPayload = AcceptRfqPayload

// OrderCreationFromQuote extracted order params from a quote
type OrderCreationFromQuote struct {
	Token string  `json:"token"`
	Side  string  `json:"side"`
	Size  float64 `json:"size"`
	Price float64 `json:"price"`
}

// MatchType RFQ match type
type MatchType string

const (
	MatchTypeComplementary MatchType = "COMPLEMENTARY"
	MatchTypeMint          MatchType = "MINT"
	MatchTypeMerge         MatchType = "MERGE"
)
