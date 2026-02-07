package client

import (
	"encoding/hex"

	"github.com/polymarket/go-order-utils/pkg/model"

	"github.com/gasparyanyur/polymarket-golang-client/types"
)

// OrderPayload is the order object sent to the CLOB API (salt, maker, signer, etc.).
type OrderPayload struct {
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

// OrderRequestPayload is the body for POST /order (order + owner + orderType + postOnly).
type OrderRequestPayload struct {
	Order     OrderPayload `json:"order"`
	Owner     string       `json:"owner"`
	OrderType string       `json:"orderType"`
	PostOnly  bool         `json:"postOnly"`
}

// SignedOrderToPayload converts a SignedOrder to the API order payload.
func SignedOrderToPayload(so *model.SignedOrder) *OrderPayload {
	o := &so.Order
	side := "SELL"
	if o.Side != nil && o.Side.Int64() == 0 {
		side = "BUY"
	}
	return &OrderPayload{
		Salt:          o.Salt.String(),
		Maker:         o.Maker.Hex(),
		Signer:        o.Signer.Hex(),
		Taker:         o.Taker.Hex(),
		TokenID:       o.TokenId.String(),
		MakerAmount:   o.MakerAmount.String(),
		TakerAmount:   o.TakerAmount.String(),
		Expiration:    o.Expiration.String(),
		Nonce:         o.Nonce.String(),
		FeeRateBps:    o.FeeRateBps.String(),
		Side:          side,
		SignatureType: int(o.SignatureType.Int64()),
		Signature:     "0x" + hex.EncodeToString(so.Signature),
	}
}

// OrderToPayload builds the request body for POST /order or /orders.
func OrderToPayload(order *model.SignedOrder, owner string, orderType types.OrderType, postOnly bool) OrderRequestPayload {
	return OrderRequestPayload{
		Order:     *SignedOrderToPayload(order),
		Owner:     owner,
		OrderType: string(orderType),
		PostOnly:  postOnly,
	}
}
