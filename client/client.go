package client

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/polymarket/go-order-utils/pkg/model"

	"github.com/gasparyanyur/polymarket-golang-client/config"
	"github.com/gasparyanyur/polymarket-golang-client/constants"
	"github.com/gasparyanyur/polymarket-golang-client/endpoints"
	"github.com/gasparyanyur/polymarket-golang-client/headers"
	"github.com/gasparyanyur/polymarket-golang-client/httputil"
	"github.com/gasparyanyur/polymarket-golang-client/orderbuilder"
	"github.com/gasparyanyur/polymarket-golang-client/signer"
	"github.com/gasparyanyur/polymarket-golang-client/types"
	"github.com/gasparyanyur/polymarket-golang-client/utils"
)

// ClobClient is the main CLOB API client (matches Python ClobClient)
type ClobClient struct {
	Host      string
	ChainID   int
	Signer    *signer.Signer
	Creds     *types.ApiCreds
	Mode      int
	Builder   *orderbuilder.OrderBuilder
	TickSizes map[string]string
	NegRisk   map[string]bool
	FeeRates  map[string]int
}

// GetHost returns the CLOB host URL (for RFQ client)
func (c *ClobClient) GetHost() string { return c.Host }

// GetSigner returns the signer (may be nil)
func (c *ClobClient) GetSigner() *signer.Signer { return c.Signer }

// GetCreds returns API credentials (may be nil)
func (c *ClobClient) GetCreds() *types.ApiCreds { return c.Creds }

// GetBuilder returns the order builder (may be nil)
func (c *ClobClient) GetBuilder() *orderbuilder.OrderBuilder { return c.Builder }

// SignedOrderToPayload converts a signed order to API payload (for RFQ).
func (c *ClobClient) SignedOrderToPayload(so *model.SignedOrder) *OrderPayload {
	return SignedOrderToPayload(so)
}

// NewClobClient creates a client. key and creds can be nil for L0 (read-only).
func NewClobClient(host string, chainID *int, key *string, creds *types.ApiCreds, signatureType *int, funder *string) (*ClobClient, error) {
	host = strings.TrimSuffix(host, "/")
	c := &ClobClient{Host: host, TickSizes: make(map[string]string), NegRisk: make(map[string]bool), FeeRates: make(map[string]int)}
	if chainID != nil {
		c.ChainID = *chainID
	}
	if key != nil && *key != "" {
		s, err := signer.NewSigner(*key, c.ChainID)
		if err != nil {
			return nil, err
		}
		c.Signer = s
		c.Builder = orderbuilder.NewOrderBuilder(s, signatureType, funder)
	}
	if creds != nil {
		c.Creds = creds
	}
	c.Mode = c.getClientMode()
	return c, nil
}

func (c *ClobClient) getClientMode() int {
	if c.Signer != nil && c.Creds != nil {
		return constants.L2
	}
	if c.Signer != nil {
		return constants.L1
	}
	return constants.L0
}

func (c *ClobClient) assertLevel1Auth() {
	if c.Mode < constants.L1 {
		panic(httputil.PolyAPIError{Message: constants.L1AuthUnavailable})
	}
}

func (c *ClobClient) assertLevel2Auth() {
	if c.Mode < constants.L2 {
		panic(httputil.PolyAPIError{Message: constants.L2AuthUnavailable})
	}
}

// AssertLevel2Auth panics if L2 auth is not available (for use by RFQ client)
func (c *ClobClient) AssertLevel2Auth() {
	c.assertLevel2Auth()
}

// ResolveTickSize returns the tick size for token (from options or server)
func (c *ClobClient) ResolveTickSize(tokenID string, tickSize *types.TickSize) (types.TickSize, error) {
	return c.resolveTickSize(tokenID, tickSize)
}

// GetAddress returns the signer's address
func (c *ClobClient) GetAddress() string {
	if c.Signer == nil {
		return ""
	}
	return c.Signer.Address()
}

// GetCollateralAddress returns the collateral token address for the chain
func (c *ClobClient) GetCollateralAddress() string {
	cfg, err := config.GetContractConfig(c.ChainID, false)
	if err != nil {
		return ""
	}
	return cfg.Collateral
}

// GetConditionalAddress returns the conditional token address
func (c *ClobClient) GetConditionalAddress() string {
	cfg, err := config.GetContractConfig(c.ChainID, false)
	if err != nil {
		return ""
	}
	return cfg.ConditionalTokens
}

// GetExchangeAddress returns the exchange contract address
func (c *ClobClient) GetExchangeAddress(negRisk bool) string {
	cfg, err := config.GetContractConfig(c.ChainID, negRisk)
	if err != nil {
		return ""
	}
	return cfg.Exchange
}

// GetOK health check (API returns "ok" string or minimal JSON)
func (c *ClobClient) GetOK() ([]byte, error) {
	return httputil.GetBytes(c.Host+"/", nil)
}

// GetServerTime returns server timestamp (API returns raw number or JSON)
func (c *ClobClient) GetServerTime() ([]byte, error) {
	return httputil.GetBytes(c.Host+endpoints.Time, nil)
}

// CreateAPIKey creates a new CLOB API key (L1)
func (c *ClobClient) CreateAPIKey(nonce *int) (*types.ApiCreds, error) {
	c.assertLevel1Auth()
	h := headers.CreateLevel1Headers(c.Signer, nonce)
	body, err := httputil.PostBytes(c.Host+endpoints.CreateAPIKey, h, nil)
	if err != nil {
		return nil, err
	}
	var creds types.ApiCreds
	if err := json.Unmarshal(body, &creds); err != nil {
		return nil, err
	}
	return &creds, nil
}

// DeriveAPIKey derives existing API key (L1)
func (c *ClobClient) DeriveAPIKey(nonce *int) (*types.ApiCreds, error) {
	c.assertLevel1Auth()
	h := headers.CreateLevel1Headers(c.Signer, nonce)
	body, err := httputil.GetBytes(c.Host+endpoints.DeriveAPIKey, h)
	if err != nil {
		return nil, err
	}
	var creds types.ApiCreds
	if err := json.Unmarshal(body, &creds); err != nil {
		return nil, err
	}
	return &creds, nil
}

// SetApiCreds sets client API credentials
func (c *ClobClient) SetApiCreds(creds *types.ApiCreds) {
	c.Creds = creds
	c.Mode = c.getClientMode()
}

// GetAPIKeys returns API keys (L2)
func (c *ClobClient) GetAPIKeys() ([]byte, error) {
	c.assertLevel2Auth()
	args := &types.RequestArgs{Method: "GET", RequestPath: endpoints.GetAPIKeys}
	h := headers.CreateLevel2Headers(c.Signer, c.Creds, args)
	return httputil.Get(c.Host+endpoints.GetAPIKeys, h)
}

// GetClosedOnlyMode (L2)
func (c *ClobClient) GetClosedOnlyMode() ([]byte, error) {
	c.assertLevel2Auth()
	args := &types.RequestArgs{Method: "GET", RequestPath: endpoints.ClosedOnly}
	h := headers.CreateLevel2Headers(c.Signer, c.Creds, args)
	return httputil.Get(c.Host+endpoints.ClosedOnly, h)
}

// DeleteAPIKey (L2)
func (c *ClobClient) DeleteAPIKey() ([]byte, error) {
	c.assertLevel2Auth()
	args := &types.RequestArgs{Method: "DELETE", RequestPath: endpoints.DeleteAPIKey}
	h := headers.CreateLevel2Headers(c.Signer, c.Creds, args)
	return httputil.Delete(c.Host+endpoints.DeleteAPIKey, h, nil, "")
}

// CreateReadonlyAPIKey (L2)
func (c *ClobClient) CreateReadonlyAPIKey() (*types.ReadonlyApiKeyResponse, error) {
	c.assertLevel2Auth()
	args := &types.RequestArgs{Method: "POST", RequestPath: endpoints.CreateReadonlyAPIKey}
	h := headers.CreateLevel2Headers(c.Signer, c.Creds, args)
	body, err := httputil.Post(c.Host+endpoints.CreateReadonlyAPIKey, h, nil, "")
	if err != nil {
		return nil, err
	}
	var out types.ReadonlyApiKeyResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetReadonlyAPIKeys (L2)
func (c *ClobClient) GetReadonlyAPIKeys() ([]byte, error) {
	c.assertLevel2Auth()
	args := &types.RequestArgs{Method: "GET", RequestPath: endpoints.GetReadonlyAPIKeys}
	h := headers.CreateLevel2Headers(c.Signer, c.Creds, args)
	return httputil.Get(c.Host+endpoints.GetReadonlyAPIKeys, h)
}

// DeleteReadonlyAPIKey (L2)
func (c *ClobClient) DeleteReadonlyAPIKey(key string) ([]byte, error) {
	c.assertLevel2Auth()
	body := struct {
		Key string `json:"key"`
	}{Key: key}
	ser, _ := json.Marshal(body)
	args := &types.RequestArgs{Method: "DELETE", RequestPath: endpoints.DeleteReadonlyAPIKey, Body: body, SerializedBody: string(ser)}
	h := headers.CreateLevel2Headers(c.Signer, c.Creds, args)
	return httputil.Delete(c.Host+endpoints.DeleteReadonlyAPIKey, h, nil, string(ser))
}

// ValidateReadonlyAPIKey public, no auth
func (c *ClobClient) ValidateReadonlyAPIKey(address, key string) ([]byte, error) {
	u := fmt.Sprintf("%s%s?address=%s&key=%s", c.Host, endpoints.ValidateReadonlyAPIKey, address, key)
	return httputil.Get(u, nil)
}

// GetMidpoint returns mid market price for token_id
func (c *ClobClient) GetMidpoint(tokenID string) ([]byte, error) {
	return httputil.Get(c.Host+endpoints.MidPoint+"?token_id="+tokenID, nil)
}

// GetMidpoints batch
func (c *ClobClient) GetMidpoints(params []types.BookParams) ([]byte, error) {
	body := make([]types.BookRequest, len(params))
	for i, p := range params {
		body[i] = types.BookRequest{TokenID: p.TokenID}
	}
	ser, _ := json.Marshal(body)
	return httputil.Post(c.Host+endpoints.MidPoints, nil, body, string(ser))
}

// GetPrice returns market price for token_id and side
func (c *ClobClient) GetPrice(tokenID, side string) ([]byte, error) {
	return httputil.Get(fmt.Sprintf("%s%s?token_id=%s&side=%s", c.Host, endpoints.Price, tokenID, side), nil)
}

// GetPrices batch
func (c *ClobClient) GetPrices(params []types.BookParams) ([]byte, error) {
	body := make([]types.PriceRequest, len(params))
	for i, p := range params {
		body[i] = types.PriceRequest{TokenID: p.TokenID, Side: p.Side}
	}
	ser, _ := json.Marshal(body)
	return httputil.Post(c.Host+endpoints.GetPrices, nil, body, string(ser))
}

// GetSpread for token_id
func (c *ClobClient) GetSpread(tokenID string) ([]byte, error) {
	return httputil.Get(c.Host+endpoints.GetSpread+"?token_id="+tokenID, nil)
}

// GetSpreads batch
func (c *ClobClient) GetSpreads(params []types.BookParams) ([]byte, error) {
	body := make([]types.BookRequest, len(params))
	for i, p := range params {
		body[i] = types.BookRequest{TokenID: p.TokenID}
	}
	ser, _ := json.Marshal(body)
	return httputil.Post(c.Host+endpoints.GetSpreads, nil, body, string(ser))
}

// GetTickSize returns minimum tick size for token_id (cached)
func (c *ClobClient) GetTickSize(tokenID string) (string, error) {
	if v, ok := c.TickSizes[tokenID]; ok {
		return v, nil
	}
	body, err := httputil.Get(c.Host+endpoints.GetTickSize+"?token_id="+tokenID, nil)
	if err != nil {
		return "", err
	}
	var res types.TickSizeResponse
	if err := json.Unmarshal(body, &res); err != nil {
		return "", err
	}
	c.TickSizes[tokenID] = res.MinimumTickSize
	return res.MinimumTickSize, nil
}

// GetNegRisk (cached)
func (c *ClobClient) GetNegRisk(tokenID string) (bool, error) {
	if v, ok := c.NegRisk[tokenID]; ok {
		return v, nil
	}
	body, err := httputil.Get(c.Host+endpoints.GetNegRisk+"?token_id="+tokenID, nil)
	if err != nil {
		return false, err
	}
	var res types.NegRiskResponse
	if err := json.Unmarshal(body, &res); err != nil {
		return false, err
	}
	c.NegRisk[tokenID] = res.NegRisk
	return res.NegRisk, nil
}

// GetFeeRateBps (cached)
func (c *ClobClient) GetFeeRateBps(tokenID string) (int, error) {
	if v, ok := c.FeeRates[tokenID]; ok {
		return v, nil
	}
	body, err := httputil.Get(c.Host+endpoints.GetFeeRate+"?token_id="+tokenID, nil)
	if err != nil {
		return 0, err
	}
	var res types.FeeRateResponse
	if err := json.Unmarshal(body, &res); err != nil {
		return 0, err
	}
	v := int(res.BaseFee)
	c.FeeRates[tokenID] = v
	return v, nil
}

func (c *ClobClient) resolveTickSize(tokenID string, tickSize *types.TickSize) (types.TickSize, error) {
	minTS, err := c.GetTickSize(tokenID)
	if err != nil {
		return "", err
	}
	min := types.TickSize(minTS)
	if tickSize != nil {
		if utils.IsTickSizeSmaller(*tickSize, min) {
			return "", fmt.Errorf("invalid tick size (%s), minimum for the market is %s", *tickSize, min)
		}
		return *tickSize, nil
	}
	return min, nil
}

func (c *ClobClient) resolveFeeRate(tokenID string, userFeeRateBps *int) (int, error) {
	marketBps, err := c.GetFeeRateBps(tokenID)
	if err != nil {
		return 0, err
	}
	if marketBps > 0 && userFeeRateBps != nil && *userFeeRateBps > 0 && *userFeeRateBps != marketBps {
		return 0, fmt.Errorf("invalid user provided fee rate: (%d), fee rate for the market must be %d", *userFeeRateBps, marketBps)
	}
	return marketBps, nil
}

// CreateOrder creates and signs a limit order (L1)
func (c *ClobClient) CreateOrder(orderArgs *types.OrderArgs, options *types.PartialCreateOrderOptions) (*model.SignedOrder, error) {
	c.assertLevel1Auth()
	var tickSizeOpt *types.TickSize
	if options != nil {
		tickSizeOpt = options.TickSize
	}
	tickSize, err := c.resolveTickSize(orderArgs.TokenID, tickSizeOpt)
	if err != nil {
		return nil, err
	}
	ts, _ := strconv.ParseFloat(string(tickSize), 64)
	if !utils.PriceValid(orderArgs.Price, tickSize) {
		return nil, fmt.Errorf("price (%f), min: %s - max: %f", orderArgs.Price, tickSize, 1-ts)
	}
	negRisk := false
	if options != nil && options.NegRisk != nil {
		negRisk = *options.NegRisk
	} else {
		negRisk, _ = c.GetNegRisk(orderArgs.TokenID)
	}
	feeBps, err := c.resolveFeeRate(orderArgs.TokenID, &orderArgs.FeeRateBps)
	if err != nil {
		return nil, err
	}
	orderArgs.FeeRateBps = feeBps
	return c.Builder.CreateOrder(orderArgs, &types.CreateOrderOptions{TickSize: tickSize, NegRisk: negRisk})
}

// CreateMarketOrder creates and signs a market order (L1)
func (c *ClobClient) CreateMarketOrder(orderArgs *types.MarketOrderArgs, options *types.PartialCreateOrderOptions) (*model.SignedOrder, error) {
	c.assertLevel1Auth()
	var tickSizeOpt *types.TickSize
	if options != nil {
		tickSizeOpt = options.TickSize
	}
	tickSize, err := c.resolveTickSize(orderArgs.TokenID, tickSizeOpt)
	if err != nil {
		return nil, err
	}
	if orderArgs.Price <= 0 {
		price, err := c.CalculateMarketPrice(orderArgs.TokenID, orderArgs.Side, orderArgs.Amount, orderArgs.OrderType)
		if err != nil {
			return nil, err
		}
		orderArgs.Price = price
	}
	if !utils.PriceValid(orderArgs.Price, tickSize) {
		ts, _ := strconv.ParseFloat(string(tickSize), 64)
		return nil, fmt.Errorf("price (%f), min: %s - max: %f", orderArgs.Price, tickSize, 1-ts)
	}
	negRisk := false
	if options != nil && options.NegRisk != nil {
		negRisk = *options.NegRisk
	} else {
		negRisk, _ = c.GetNegRisk(orderArgs.TokenID)
	}
	feeBps, err := c.resolveFeeRate(orderArgs.TokenID, &orderArgs.FeeRateBps)
	if err != nil {
		return nil, err
	}
	orderArgs.FeeRateBps = feeBps
	return c.Builder.CreateMarketOrder(orderArgs, &types.CreateOrderOptions{TickSize: tickSize, NegRisk: negRisk})
}

// PostOrders posts multiple orders (L2)
func (c *ClobClient) PostOrders(args []types.PostOrdersArgs) ([]byte, error) {
	c.assertLevel2Auth()
	body := make([]OrderRequestPayload, len(args))
	for i, arg := range args {
		if arg.Order == nil {
			return nil, fmt.Errorf("order must be non-nil")
		}
		body[i] = OrderToPayload(arg.Order, c.Creds.APIKey, arg.OrderType, arg.PostOnly)
	}
	ser, _ := json.Marshal(body)
	argsReq := &types.RequestArgs{Method: "POST", RequestPath: endpoints.PostOrders, Body: body, SerializedBody: string(ser)}
	h := headers.CreateLevel2Headers(c.Signer, c.Creds, argsReq)
	return httputil.Post(c.Host+endpoints.PostOrders, h, nil, string(ser))
}

// PostOrder posts a single order (L2)
func (c *ClobClient) PostOrder(order *model.SignedOrder, orderType types.OrderType, postOnly bool) ([]byte, error) {
	if postOnly && orderType != types.OrderTypeGTC && orderType != types.OrderTypeGTD {
		return nil, fmt.Errorf("post_only orders can only be of type GTC or GTD")
	}
	c.assertLevel2Auth()
	body := OrderToPayload(order, c.Creds.APIKey, orderType, postOnly)
	ser, _ := json.Marshal(body)
	fmt.Println("PostOrder request body:", string(ser))
	argsReq := &types.RequestArgs{Method: "POST", RequestPath: endpoints.PostOrder, Body: body, SerializedBody: string(ser)}
	h := headers.CreateLevel2Headers(c.Signer, c.Creds, argsReq)
	return httputil.Post(c.Host+endpoints.PostOrder, h, nil, string(ser))
}

// CreateAndPostOrder creates and posts an order
func (c *ClobClient) CreateAndPostOrder(orderArgs *types.OrderArgs, options *types.PartialCreateOrderOptions) ([]byte, error) {
	ord, err := c.CreateOrder(orderArgs, options)
	if err != nil {
		return nil, err
	}
	return c.PostOrder(ord, types.OrderTypeGTC, false)
}

// Cancel cancels an order (L2)
func (c *ClobClient) Cancel(orderID string) ([]byte, error) {
	c.assertLevel2Auth()
	body := types.CancelBody{OrderID: orderID}
	ser, _ := json.Marshal(body)
	argsReq := &types.RequestArgs{Method: "DELETE", RequestPath: endpoints.Cancel, Body: body, SerializedBody: string(ser)}
	h := headers.CreateLevel2Headers(c.Signer, c.Creds, argsReq)
	return httputil.Delete(c.Host+endpoints.Cancel, h, nil, string(ser))
}

// CancelOrders cancels multiple orders (L2)
func (c *ClobClient) CancelOrders(orderIDs []string) ([]byte, error) {
	c.assertLevel2Auth()
	ser, _ := json.Marshal(orderIDs)
	argsReq := &types.RequestArgs{Method: "DELETE", RequestPath: endpoints.CancelOrders, Body: orderIDs, SerializedBody: string(ser)}
	h := headers.CreateLevel2Headers(c.Signer, c.Creds, argsReq)
	return httputil.Delete(c.Host+endpoints.CancelOrders, h, nil, string(ser))
}

// CancelAll cancels all orders (L2)
func (c *ClobClient) CancelAll() ([]byte, error) {
	c.assertLevel2Auth()
	argsReq := &types.RequestArgs{Method: "DELETE", RequestPath: endpoints.CancelAll}
	h := headers.CreateLevel2Headers(c.Signer, c.Creds, argsReq)
	return httputil.Delete(c.Host+endpoints.CancelAll, h, nil, "")
}

// PostHeartbeat (L2)
func (c *ClobClient) PostHeartbeat(heartbeatID *string) ([]byte, error) {
	c.assertLevel2Auth()
	body := types.HeartbeatBody{HeartbeatID: heartbeatID}
	ser, _ := json.Marshal(body)
	argsReq := &types.RequestArgs{Method: "POST", RequestPath: endpoints.PostHeartbeat, Body: body, SerializedBody: string(ser)}
	h := headers.CreateLevel2Headers(c.Signer, c.Creds, argsReq)
	return httputil.Post(c.Host+endpoints.PostHeartbeat, h, nil, string(ser))
}

// CancelMarketOrders (L2)
func (c *ClobClient) CancelMarketOrders(market, assetID string) ([]byte, error) {
	c.assertLevel2Auth()
	body := types.CancelMarketBody{Market: market, AssetID: assetID}
	ser, _ := json.Marshal(body)
	argsReq := &types.RequestArgs{Method: "DELETE", RequestPath: endpoints.CancelMarketOrders, Body: body, SerializedBody: string(ser)}
	h := headers.CreateLevel2Headers(c.Signer, c.Creds, argsReq)
	return httputil.Delete(c.Host+endpoints.CancelMarketOrders, h, nil, string(ser))
}

// GetOrders returns open orders (L2), paginating until end cursor
func (c *ClobClient) GetOrders(params *types.OpenOrderParams, nextCursor string) ([]types.ClobOrder, error) {
	c.assertLevel2Auth()
	if nextCursor == "" {
		nextCursor = "MA=="
	}
	argsReq := &types.RequestArgs{Method: "GET", RequestPath: endpoints.Orders}
	h := headers.CreateLevel2Headers(c.Signer, c.Creds, argsReq)
	var results []types.ClobOrder
	for nextCursor != constants.EndCursor {
		u := httputil.AddQueryOpenOrdersParams(c.Host+endpoints.Orders, params, nextCursor)
		body, err := httputil.Get(u, h)
		if err != nil {
			return nil, err
		}
		var page types.PaginatedDataResponse
		if err := json.Unmarshal(body, &page); err != nil {
			return nil, err
		}
		nextCursor = page.NextCursor
		for _, raw := range page.Data {
			var o types.ClobOrder
			if err := json.Unmarshal(raw, &o); err != nil {
				continue
			}
			results = append(results, o)
		}
	}
	return results, nil
}

// GetOrderBook returns order book for token_id
func (c *ClobClient) GetOrderBook(tokenID string) (*types.OrderBookSummary, error) {
	body, err := httputil.Get(c.Host+endpoints.GetOrderBook+"?token_id="+tokenID, nil)
	if err != nil {
		return nil, err
	}
	var ob types.OrderBookSummary
	if err := json.Unmarshal(body, &ob); err != nil {
		return nil, err
	}
	return &ob, nil
}

// GetOrderBooks batch
func (c *ClobClient) GetOrderBooks(params []types.BookParams) ([]*types.OrderBookSummary, error) {
	body := make([]types.BookRequest, len(params))
	for i, p := range params {
		body[i] = types.BookRequest{TokenID: p.TokenID}
	}
	ser, _ := json.Marshal(body)
	res, err := httputil.Post(c.Host+endpoints.GetOrderBooks, nil, body, string(ser))
	if err != nil {
		return nil, err
	}
	var raw []types.OrderBookSummary
	if err := json.Unmarshal(res, &raw); err != nil {
		return nil, err
	}
	out := make([]*types.OrderBookSummary, len(raw))
	for i := range raw {
		out[i] = &raw[i]
	}
	return out, nil
}

// GetOrderBookHash returns server-compatible hash of order book
func (c *ClobClient) GetOrderBookHash(ob *types.OrderBookSummary) string {
	return utils.GenerateOrderbookSummaryHash(ob)
}

// GetOrder returns a single order (L2)
func (c *ClobClient) GetOrder(orderID string) (*types.ClobOrder, error) {
	c.assertLevel2Auth()
	path := endpoints.GetOrder + orderID
	argsReq := &types.RequestArgs{Method: "GET", RequestPath: path}
	h := headers.CreateLevel2Headers(c.Signer, c.Creds, argsReq)
	body, err := httputil.Get(c.Host+path, h)
	if err != nil {
		return nil, err
	}
	var o types.ClobOrder
	if err := json.Unmarshal(body, &o); err != nil {
		return nil, err
	}
	return &o, nil
}

// GetTrades returns trade history (L2)
func (c *ClobClient) GetTrades(params *types.TradeParams, nextCursor string) ([]types.ClobTrade, error) {
	c.assertLevel2Auth()
	if nextCursor == "" {
		nextCursor = "MA=="
	}
	argsReq := &types.RequestArgs{Method: "GET", RequestPath: endpoints.Trades}
	h := headers.CreateLevel2Headers(c.Signer, c.Creds, argsReq)
	var results []types.ClobTrade
	for nextCursor != constants.EndCursor {
		u := httputil.AddQueryTradeParams(c.Host+endpoints.Trades, params, nextCursor)
		body, err := httputil.Get(u, h)
		if err != nil {
			return nil, err
		}
		var page types.PaginatedDataResponse
		if err := json.Unmarshal(body, &page); err != nil {
			return nil, err
		}
		nextCursor = page.NextCursor
		for _, raw := range page.Data {
			var t types.ClobTrade
			if err := json.Unmarshal(raw, &t); err != nil {
				continue
			}
			results = append(results, t)
		}
	}
	return results, nil
}

// GetLastTradePrice for token_id
func (c *ClobClient) GetLastTradePrice(tokenID string) ([]byte, error) {
	return httputil.Get(c.Host+endpoints.GetLastTradePrice+"?token_id="+tokenID, nil)
}

// GetLastTradesPrices batch
func (c *ClobClient) GetLastTradesPrices(params []types.BookParams) ([]byte, error) {
	body := make([]types.BookRequest, len(params))
	for i, p := range params {
		body[i] = types.BookRequest{TokenID: p.TokenID}
	}
	ser, _ := json.Marshal(body)
	return httputil.Post(c.Host+endpoints.GetLastTradesPrices, nil, body, string(ser))
}

// GetNotifications (L2)
func (c *ClobClient) GetNotifications() ([]byte, error) {
	c.assertLevel2Auth()
	argsReq := &types.RequestArgs{Method: "GET", RequestPath: endpoints.GetNotifications}
	h := headers.CreateLevel2Headers(c.Signer, c.Creds, argsReq)
	u := fmt.Sprintf("%s%s?signature_type=%d", c.Host, endpoints.GetNotifications, c.Builder.SigType)
	return httputil.Get(u, h)
}

// DropNotifications (L2)
func (c *ClobClient) DropNotifications(params *types.DropNotificationParams) ([]byte, error) {
	c.assertLevel2Auth()
	argsReq := &types.RequestArgs{Method: "DELETE", RequestPath: endpoints.DropNotifications}
	h := headers.CreateLevel2Headers(c.Signer, c.Creds, argsReq)
	u := httputil.DropNotificationsQueryParams(c.Host+endpoints.DropNotifications, params)
	return httputil.Delete(u, h, nil, "")
}

// GetBalanceAllowance (L2)
func (c *ClobClient) GetBalanceAllowance(params *types.BalanceAllowanceParams) ([]byte, error) {
	c.assertLevel2Auth()
	if params != nil && params.SignatureType == -1 {
		params.SignatureType = c.Builder.SigType
	}
	argsReq := &types.RequestArgs{Method: "GET", RequestPath: endpoints.GetBalanceAllowance}
	h := headers.CreateLevel2Headers(c.Signer, c.Creds, argsReq)
	u := httputil.AddBalanceAllowanceParamsToURL(c.Host+endpoints.GetBalanceAllowance, params)
	return httputil.Get(u, h)
}

// UpdateBalanceAllowance (L2)
func (c *ClobClient) UpdateBalanceAllowance(params *types.BalanceAllowanceParams) ([]byte, error) {
	c.assertLevel2Auth()
	if params != nil && params.SignatureType == -1 {
		params.SignatureType = c.Builder.SigType
	}
	argsReq := &types.RequestArgs{Method: "GET", RequestPath: endpoints.UpdateBalanceAllowance}
	h := headers.CreateLevel2Headers(c.Signer, c.Creds, argsReq)
	u := httputil.AddBalanceAllowanceParamsToURL(c.Host+endpoints.UpdateBalanceAllowance, params)
	return httputil.Get(u, h)
}

// IsOrderScoring (L2)
func (c *ClobClient) IsOrderScoring(params *types.OrderScoringParams) ([]byte, error) {
	c.assertLevel2Auth()
	argsReq := &types.RequestArgs{Method: "GET", RequestPath: endpoints.IsOrderScoring}
	h := headers.CreateLevel2Headers(c.Signer, c.Creds, argsReq)
	u := httputil.AddOrderScoringParamsToURL(c.Host+endpoints.IsOrderScoring, params)
	return httputil.Get(u, h)
}

// AreOrdersScoring (L2)
func (c *ClobClient) AreOrdersScoring(params *types.OrdersScoringParams) ([]byte, error) {
	c.assertLevel2Auth()
	ser, _ := json.Marshal(params.OrderIDs)
	argsReq := &types.RequestArgs{Method: "POST", RequestPath: endpoints.AreOrdersScoring, Body: params.OrderIDs, SerializedBody: string(ser)}
	h := headers.CreateLevel2Headers(c.Signer, c.Creds, argsReq)
	return httputil.Post(c.Host+endpoints.AreOrdersScoring, h, nil, string(ser))
}

// GetSamplingMarkets returns sampling markets as raw JSON bytes.
func (c *ClobClient) GetSamplingMarkets(nextCursor string) ([]byte, error) {
	if nextCursor == "" {
		nextCursor = "MA=="
	}
	return httputil.Get(c.Host+endpoints.GetSamplingMarkets+"?next_cursor="+nextCursor, nil)
}

// GetSamplingSimplifiedMarkets returns sampling simplified markets as raw JSON bytes.
func (c *ClobClient) GetSamplingSimplifiedMarkets(nextCursor string) ([]byte, error) {
	if nextCursor == "" {
		nextCursor = "MA=="
	}
	return httputil.Get(c.Host+endpoints.GetSamplingSimplifiedMarkets+"?next_cursor="+nextCursor, nil)
}

// GetMarkets returns markets as raw JSON bytes.
func (c *ClobClient) GetMarkets(nextCursor string) ([]byte, error) {
	if nextCursor == "" {
		nextCursor = "MA=="
	}
	return httputil.Get(c.Host+endpoints.GetMarkets+"?next_cursor="+nextCursor, nil)
}

// GetSimplifiedMarkets returns simplified markets as raw JSON bytes.
func (c *ClobClient) GetSimplifiedMarkets(nextCursor string) ([]byte, error) {
	if nextCursor == "" {
		nextCursor = "MA=="
	}
	return httputil.Get(c.Host+endpoints.GetSimplifiedMarkets+"?next_cursor="+nextCursor, nil)
}

// GetMarket returns market by condition_id as raw JSON bytes.
func (c *ClobClient) GetMarket(conditionID string) ([]byte, error) {
	return httputil.Get(c.Host+endpoints.GetMarket+conditionID, nil)
}

// GetMarketTradesEvents returns market trades events by condition_id as raw JSON bytes.
func (c *ClobClient) GetMarketTradesEvents(conditionID string) ([]byte, error) {
	return httputil.Get(c.Host+endpoints.GetMarketTradesEvents+conditionID, nil)
}

// CalculateMarketPrice computes matching price for a market order
func (c *ClobClient) CalculateMarketPrice(tokenID, side string, amount float64, orderType types.OrderType) (float64, error) {
	book, err := c.GetOrderBook(tokenID)
	if err != nil {
		return 0, err
	}
	if book == nil {
		return 0, fmt.Errorf("no orderbook")
	}
	if side == constants.BUY {
		if len(book.Asks) == 0 {
			return 0, fmt.Errorf("no match")
		}
		return c.Builder.CalculateBuyMarketPrice(book.Asks, amount, orderType)
	}
	if len(book.Bids) == 0 {
		return 0, fmt.Errorf("no match")
	}
	return c.Builder.CalculateSellMarketPrice(book.Bids, amount, orderType)
}
