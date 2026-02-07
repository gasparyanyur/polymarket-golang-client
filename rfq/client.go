package rfq

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/polymarket/go-order-utils/pkg/model"

	"github.com/gasparyanyur/polymarket-golang-client/client"
	"github.com/gasparyanyur/polymarket-golang-client/constants"
	"github.com/gasparyanyur/polymarket-golang-client/endpoints"
	"github.com/gasparyanyur/polymarket-golang-client/headers"
	"github.com/gasparyanyur/polymarket-golang-client/httputil"
	"github.com/gasparyanyur/polymarket-golang-client/orderbuilder"
	"github.com/gasparyanyur/polymarket-golang-client/signer"
	"github.com/gasparyanyur/polymarket-golang-client/types"
	"github.com/gasparyanyur/polymarket-golang-client/utils"
)

// OrderPayloadProvider provides order payload for RFQ accept/approve.
type OrderPayloadProvider interface {
	SignedOrderToPayload(*model.SignedOrder) *client.OrderPayload
}

// ParentClient is the interface required by the RFQ client (implemented by *client.ClobClient)
type ParentClient interface {
	GetHost() string
	GetSigner() *signer.Signer
	GetCreds() *types.ApiCreds
	CreateOrder(*types.OrderArgs, *types.PartialCreateOrderOptions) (*model.SignedOrder, error)
	ResolveTickSize(string, *types.TickSize) (types.TickSize, error)
	AssertLevel2Auth()
	GetBuilder() *orderbuilder.OrderBuilder
	OrderPayloadProvider
}

// Client is the RFQ client (create via rfq.NewClient(clobClient))
type Client struct {
	Parent ParentClient
}

// NewClient returns an RFQ client backed by the given parent (e.g. *client.ClobClient)
func NewClient(parent ParentClient) *Client {
	return &Client{Parent: parent}
}

func (r *Client) ensureL2Auth() {
	r.Parent.AssertLevel2Auth()
}

func (r *Client) getL2Headers(method, requestPath, serializedBody string, body interface{}) map[string]string {
	args := &types.RequestArgs{Method: method, RequestPath: requestPath, Body: body, SerializedBody: serializedBody}
	return headers.CreateLevel2Headers(r.Parent.GetSigner(), r.Parent.GetCreds(), args)
}

func (r *Client) buildURL(path string) string {
	return r.Parent.GetHost() + path
}

// CreateRfqRequest creates and posts an RFQ request (L2)
func (r *Client) CreateRfqRequest(userRequest *RfqUserRequest, options *types.PartialCreateOrderOptions) ([]byte, error) {
	r.ensureL2Auth()
	tickSize, err := r.Parent.ResolveTickSize(userRequest.TokenID, options.TickSize)
	if err != nil {
		return nil, err
	}
	rc := orderbuilder.RoundingConfig[tickSize]
	roundedPrice := utils.RoundNormal(userRequest.Price, rc.Price)
	roundedSize := utils.RoundDown(userRequest.Size, rc.Size)
	priceStr := strconv.FormatFloat(roundedPrice, 'f', rc.Price, 64)
	sizeStr := strconv.FormatFloat(roundedSize, 'f', rc.Size, 64)
	sizeNum, _ := strconv.ParseFloat(sizeStr, 64)
	priceNum, _ := strconv.ParseFloat(priceStr, 64)
	userType := r.Parent.GetBuilder().SigType

	var assetIn, assetOut string
	var amountIn, amountOut int64
	if userRequest.Side == constants.BUY {
		amountIn = ParseUnits(sizeStr, CollateralTokenDecimals)
		usdcAmount := sizeNum * priceNum
		usdcStr := strconv.FormatFloat(usdcAmount, 'f', rc.Amount, 64)
		amountOut = ParseUnits(usdcStr, CollateralTokenDecimals)
		assetIn = userRequest.TokenID
		assetOut = "0"
	} else {
		usdcAmount := sizeNum * priceNum
		usdcStr := strconv.FormatFloat(usdcAmount, 'f', rc.Amount, 64)
		amountIn = ParseUnits(usdcStr, CollateralTokenDecimals)
		amountOut = ParseUnits(sizeStr, CollateralTokenDecimals)
		assetIn = "0"
		assetOut = userRequest.TokenID
	}
	body := CreateRfqRequestPayload{
		AssetIn:   assetIn,
		AssetOut:  assetOut,
		AmountIn:  strconv.FormatInt(amountIn, 10),
		AmountOut: strconv.FormatInt(amountOut, 10),
		UserType:  userType,
	}
	ser, _ := json.Marshal(body)
	h := r.getL2Headers("POST", endpoints.CreateRfqRequest, string(ser), body)
	return httputil.Post(r.buildURL(endpoints.CreateRfqRequest), h, nil, string(ser))
}

// CancelRfqRequest cancels an RFQ request (L2)
func (r *Client) CancelRfqRequest(params *CancelRfqRequestParams) ([]byte, error) {
	r.ensureL2Auth()
	body := struct {
		RequestID string `json:"requestId"`
	}{RequestID: params.RequestID}
	ser, _ := json.Marshal(body)
	h := r.getL2Headers("DELETE", endpoints.CancelRfqRequest, string(ser), body)
	return httputil.Delete(r.buildURL(endpoints.CancelRfqRequest), h, nil, string(ser))
}

// GetRfqRequests returns RFQ requests (L2)
func (r *Client) GetRfqRequests(params *GetRfqRequestsParams) ([]byte, error) {
	r.ensureL2Auth()
	h := r.getL2Headers("GET", endpoints.GetRfqRequests, "", nil)
	url := r.buildURL(endpoints.GetRfqRequests)
	if q := BuildRfqRequestsQueryParams(params); q != "" {
		url += "?" + q
	}
	return httputil.Get(url, h)
}

// CreateRfqQuote creates and posts an RFQ quote (L2)
func (r *Client) CreateRfqQuote(userQuote *RfqUserQuote, options *types.PartialCreateOrderOptions) ([]byte, error) {
	r.ensureL2Auth()
	tickSize, err := r.Parent.ResolveTickSize(userQuote.TokenID, options.TickSize)
	if err != nil {
		return nil, err
	}
	rc := orderbuilder.RoundingConfig[tickSize]
	roundedPrice := utils.RoundNormal(userQuote.Price, rc.Price)
	roundedSize := utils.RoundDown(userQuote.Size, rc.Size)
	priceStr := strconv.FormatFloat(roundedPrice, 'f', rc.Price, 64)
	sizeStr := strconv.FormatFloat(roundedSize, 'f', rc.Size, 64)
	sizeNum, _ := strconv.ParseFloat(sizeStr, 64)
	priceNum, _ := strconv.ParseFloat(priceStr, 64)
	userType := r.Parent.GetBuilder().SigType

	var assetIn, assetOut string
	var amountIn, amountOut int64
	if userQuote.Side == constants.BUY {
		amountIn = ParseUnits(sizeStr, CollateralTokenDecimals)
		usdcAmount := sizeNum * priceNum
		usdcStr := strconv.FormatFloat(usdcAmount, 'f', rc.Amount, 64)
		amountOut = ParseUnits(usdcStr, CollateralTokenDecimals)
		assetIn = userQuote.TokenID
		assetOut = "0"
	} else {
		usdcAmount := sizeNum * priceNum
		usdcStr := strconv.FormatFloat(usdcAmount, 'f', rc.Amount, 64)
		amountIn = ParseUnits(usdcStr, CollateralTokenDecimals)
		amountOut = ParseUnits(sizeStr, CollateralTokenDecimals)
		assetIn = "0"
		assetOut = userQuote.TokenID
	}
	body := CreateRfqQuotePayload{
		RequestID: userQuote.RequestID,
		AssetIn:   assetIn,
		AssetOut:  assetOut,
		AmountIn:  strconv.FormatInt(amountIn, 10),
		AmountOut: strconv.FormatInt(amountOut, 10),
		UserType:  userType,
	}
	ser, _ := json.Marshal(body)
	h := r.getL2Headers("POST", endpoints.CreateRfqQuote, string(ser), body)
	return httputil.Post(r.buildURL(endpoints.CreateRfqQuote), h, nil, string(ser))
}

// GetRfqRequesterQuotes returns quotes on requests created by the user (L2)
func (r *Client) GetRfqRequesterQuotes(params *GetRfqQuotesParams) ([]byte, error) {
	r.ensureL2Auth()
	h := r.getL2Headers("GET", endpoints.GetRfqRequesterQuotes, "", nil)
	u := r.buildURL(endpoints.GetRfqRequesterQuotes)
	if q := BuildRfqQuotesQueryParams(params); q != "" {
		u += "?" + q
	}
	return httputil.Get(u, h)
}

// GetRfqQuoterQuotes returns quotes created by the user (L2)
func (r *Client) GetRfqQuoterQuotes(params *GetRfqQuotesParams) ([]byte, error) {
	r.ensureL2Auth()
	h := r.getL2Headers("GET", endpoints.GetRfqQuoterQuotes, "", nil)
	u := r.buildURL(endpoints.GetRfqQuoterQuotes)
	if q := BuildRfqQuotesQueryParams(params); q != "" {
		u += "?" + q
	}
	return httputil.Get(u, h)
}

// GetRfqBestQuote returns the best quote for a request (L2)
func (r *Client) GetRfqBestQuote(params *GetRfqBestQuoteParams) ([]byte, error) {
	r.ensureL2Auth()
	h := r.getL2Headers("GET", endpoints.GetRfqBestQuote, "", nil)
	url := r.buildURL(endpoints.GetRfqBestQuote)
	if params != nil && params.RequestID != "" {
		url += "?requestId=" + params.RequestID
	}
	return httputil.Get(url, h)
}

// CancelRfqQuote cancels an RFQ quote (L2)
func (r *Client) CancelRfqQuote(params *CancelRfqQuoteParams) ([]byte, error) {
	r.ensureL2Auth()
	body := struct {
		QuoteID string `json:"quoteId"`
	}{QuoteID: params.QuoteID}
	ser, _ := json.Marshal(body)
	h := r.getL2Headers("DELETE", endpoints.CancelRfqQuote, string(ser), body)
	return httputil.Delete(r.buildURL(endpoints.CancelRfqQuote), h, nil, string(ser))
}

// RfqQuotesResponse API response for GetRfqRequesterQuotes
type RfqQuotesResponse struct {
	Data []RfqQuote `json:"data"`
}

// AcceptRfqQuote requester accepts a quote (L2): fetches quote, creates order, submits acceptance
func (r *Client) AcceptRfqQuote(params *AcceptQuoteParams) ([]byte, error) {
	r.ensureL2Auth()
	body, err := r.GetRfqRequesterQuotes(&GetRfqQuotesParams{QuoteIDs: []string{params.QuoteID}})
	if err != nil {
		return nil, err
	}
	var res RfqQuotesResponse
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, err
	}
	if len(res.Data) == 0 {
		return nil, fmt.Errorf("RFQ quote not found")
	}
	quote := res.Data[0]
	ocr := orderCreationFromQuote(quote)
	orderArgs := &types.OrderArgs{
		TokenID:    ocr.Token,
		Price:      ocr.Price,
		Size:       ocr.Size,
		Side:       ocr.Side,
		Expiration: params.Expiration,
	}
	order, err := r.Parent.CreateOrder(orderArgs, nil)
	if err != nil {
		return nil, err
	}
	op := r.Parent.SignedOrderToPayload(order)
	acceptPayload := AcceptRfqPayload{
		RequestID:     params.RequestID,
		QuoteID:       params.QuoteID,
		Owner:         r.Parent.GetCreds().APIKey,
		Salt:          op.Salt,
		Maker:         op.Maker,
		Signer:        op.Signer,
		Taker:         op.Taker,
		TokenID:       op.TokenID,
		MakerAmount:   op.MakerAmount,
		TakerAmount:   op.TakerAmount,
		Expiration:    op.Expiration,
		Nonce:         op.Nonce,
		FeeRateBps:    op.FeeRateBps,
		Side:          ocr.Side,
		SignatureType: op.SignatureType,
		Signature:     op.Signature,
	}
	ser, _ := json.Marshal(acceptPayload)
	h := r.getL2Headers("POST", endpoints.RfqRequestsAccept, string(ser), acceptPayload)
	return httputil.Post(r.buildURL(endpoints.RfqRequestsAccept), h, nil, string(ser))
}

// ApproveRfqOrder quoter approves an order (L2)
func (r *Client) ApproveRfqOrder(params *ApproveOrderParams) ([]byte, error) {
	r.ensureL2Auth()
	body, err := r.GetRfqQuoterQuotes(&GetRfqQuotesParams{QuoteIDs: []string{params.QuoteID}})
	if err != nil {
		return nil, err
	}
	var res RfqQuotesResponse
	if err := json.Unmarshal(body, &res); err != nil {
		return nil, err
	}
	if len(res.Data) == 0 {
		return nil, fmt.Errorf("RFQ quote not found")
	}
	quote := res.Data[0]
	side := quote.Side
	if side == "" {
		side = constants.BUY
	}
	var size float64
	if side == constants.BUY {
		size = quote.SizeIn
	} else {
		size = quote.SizeOut
	}
	orderArgs := &types.OrderArgs{
		TokenID:    quote.Token,
		Price:      quote.Price,
		Size:       size,
		Side:       side,
		Expiration: params.Expiration,
	}
	order, err := r.Parent.CreateOrder(orderArgs, nil)
	if err != nil {
		return nil, err
	}
	op := r.Parent.SignedOrderToPayload(order)
	approvePayload := ApproveRfqPayload{
		RequestID:     params.RequestID,
		QuoteID:       params.QuoteID,
		Owner:         r.Parent.GetCreds().APIKey,
		Salt:          op.Salt,
		Maker:         op.Maker,
		Signer:        op.Signer,
		Taker:         op.Taker,
		TokenID:       op.TokenID,
		MakerAmount:   op.MakerAmount,
		TakerAmount:   op.TakerAmount,
		Expiration:    op.Expiration,
		Nonce:         op.Nonce,
		FeeRateBps:    op.FeeRateBps,
		Side:          side,
		SignatureType: op.SignatureType,
		Signature:     op.Signature,
	}
	ser, _ := json.Marshal(approvePayload)
	h := r.getL2Headers("POST", endpoints.RfqQuoteApprove, string(ser), approvePayload)
	return httputil.Post(r.buildURL(endpoints.RfqQuoteApprove), h, nil, string(ser))
}

// RfqConfig returns RFQ configuration (L2)
func (r *Client) RfqConfig() ([]byte, error) {
	r.ensureL2Auth()
	h := r.getL2Headers("GET", endpoints.RfqConfig, "", nil)
	return httputil.Get(r.buildURL(endpoints.RfqConfig), h)
}

func orderCreationFromQuote(quote RfqQuote) OrderCreationFromQuote {
	matchType := quote.MatchType
	if matchType == "" {
		matchType = string(MatchTypeComplementary)
	}
	side := quote.Side
	if side == "" {
		side = constants.BUY
	}
	var ocr OrderCreationFromQuote
	if matchType == string(MatchTypeComplementary) {
		if quote.Token == "" {
			return ocr
		}
		ocr.Token = quote.Token
		ocr.Price = quote.Price
		if side == constants.BUY {
			ocr.Side = constants.SELL
			ocr.Size = quote.SizeOut
		} else {
			ocr.Side = constants.BUY
			ocr.Size = quote.SizeIn
		}
		return ocr
	}
	if matchType == string(MatchTypeMint) || matchType == string(MatchTypeMerge) {
		if quote.Complement == "" {
			return ocr
		}
		ocr.Token = quote.Complement
		ocr.Side = side
		ocr.Price = 1 - quote.Price
		if side == constants.BUY {
			ocr.Size = quote.SizeIn
		} else {
			ocr.Size = quote.SizeOut
		}
		return ocr
	}
	return ocr
}
