package orderbuilder

import (
	"fmt"
	"math/big"
	"strconv"

	"github.com/polymarket/go-order-utils/pkg/builder"
	"github.com/polymarket/go-order-utils/pkg/model"
	ordutils "github.com/polymarket/go-order-utils/pkg/utils"

	"github.com/gasparyanyur/polymarket-golang-client/config"
	"github.com/gasparyanyur/polymarket-golang-client/constants"
	"github.com/gasparyanyur/polymarket-golang-client/signer"
	"github.com/gasparyanyur/polymarket-golang-client/types"
	"github.com/gasparyanyur/polymarket-golang-client/utils"
)

// RoundingConfig maps tick size to price/size/amount decimal config (matches Python ROUNDING_CONFIG)
var RoundingConfig = map[types.TickSize]types.RoundConfig{
	types.TickSize01:    {Price: 1, Size: 2, Amount: 3},
	types.TickSize001:   {Price: 2, Size: 2, Amount: 4},
	types.TickSize0001:  {Price: 3, Size: 2, Amount: 5},
	types.TickSize00001: {Price: 4, Size: 2, Amount: 6},
}

// OrderBuilder builds and signs orders using go-order-utils
type OrderBuilder struct {
	Signer          *signer.Signer
	SigType         int // model.EOA, model.POLY_PROXY, model.POLY_GNOSIS_SAFE
	Funder          string
	chainID         *big.Int
	exchangeBuilder *builder.ExchangeOrderBuilderImpl
}

// NewOrderBuilder creates an order builder
func NewOrderBuilder(s *signer.Signer, sigType *int, funder *string) *OrderBuilder {
	sig := model.EOA
	if sigType != nil {
		sig = *sigType
	}
	f := s.Address()
	if funder != nil && *funder != "" {
		f = *funder
	}
	chainID := big.NewInt(int64(s.GetChainID()))
	return &OrderBuilder{
		Signer:          s,
		SigType:         sig,
		Funder:          f,
		chainID:         chainID,
		exchangeBuilder: builder.NewExchangeOrderBuilderImpl(chainID, ordutils.GenerateRandomSalt),
	}
}

func (ob *OrderBuilder) getOrderAmounts(side string, size, price float64, rc types.RoundConfig) (model.Side, int64, int64, error) {
	rawPrice := utils.RoundNormal(price, rc.Price)
	if side == constants.BUY {
		rawTakerAmt := utils.RoundDown(size, rc.Size)
		rawMakerAmt := rawTakerAmt * rawPrice
		if utils.DecimalPlaces(rawMakerAmt) > rc.Amount {
			rawMakerAmt = utils.RoundUp(rawMakerAmt, rc.Amount+4)
			if utils.DecimalPlaces(rawMakerAmt) > rc.Amount {
				rawMakerAmt = utils.RoundDown(rawMakerAmt, rc.Amount)
			}
		}
		return model.BUY, utils.ToTokenDecimals(rawMakerAmt), utils.ToTokenDecimals(rawTakerAmt), nil
	}
	if side == constants.SELL {
		rawMakerAmt := utils.RoundDown(size, rc.Size)
		rawTakerAmt := rawMakerAmt * rawPrice
		if utils.DecimalPlaces(rawTakerAmt) > rc.Amount {
			rawTakerAmt = utils.RoundUp(rawTakerAmt, rc.Amount+4)
			if utils.DecimalPlaces(rawTakerAmt) > rc.Amount {
				rawTakerAmt = utils.RoundDown(rawTakerAmt, rc.Amount)
			}
		}
		return model.SELL, utils.ToTokenDecimals(rawMakerAmt), utils.ToTokenDecimals(rawTakerAmt), nil
	}
	return 0, 0, 0, fmt.Errorf("order_args.side must be %q or %q", constants.BUY, constants.SELL)
}

func (ob *OrderBuilder) getMarketOrderAmounts(side string, amount, price float64, rc types.RoundConfig) (model.Side, int64, int64, error) {
	rawPrice := utils.RoundNormal(price, rc.Price)
	if side == constants.BUY {
		rawMakerAmt := utils.RoundDown(amount, rc.Size)
		rawTakerAmt := rawMakerAmt / rawPrice
		if utils.DecimalPlaces(rawTakerAmt) > rc.Amount {
			rawTakerAmt = utils.RoundUp(rawTakerAmt, rc.Amount+4)
			if utils.DecimalPlaces(rawTakerAmt) > rc.Amount {
				rawTakerAmt = utils.RoundDown(rawTakerAmt, rc.Amount)
			}
		}
		return model.BUY, utils.ToTokenDecimals(rawMakerAmt), utils.ToTokenDecimals(rawTakerAmt), nil
	}
	if side == constants.SELL {
		rawMakerAmt := utils.RoundDown(amount, rc.Size)
		rawTakerAmt := rawMakerAmt * rawPrice
		if utils.DecimalPlaces(rawTakerAmt) > rc.Amount {
			rawTakerAmt = utils.RoundUp(rawTakerAmt, rc.Amount+4)
			if utils.DecimalPlaces(rawTakerAmt) > rc.Amount {
				rawTakerAmt = utils.RoundDown(rawTakerAmt, rc.Amount)
			}
		}
		return model.SELL, utils.ToTokenDecimals(rawMakerAmt), utils.ToTokenDecimals(rawTakerAmt), nil
	}
	return 0, 0, 0, fmt.Errorf("order_args.side must be %q or %q", constants.BUY, constants.SELL)
}

// CreateOrder builds and signs a limit order
func (ob *OrderBuilder) CreateOrder(orderArgs *types.OrderArgs, options *types.CreateOrderOptions) (*model.SignedOrder, error) {
	rc := RoundingConfig[options.TickSize]
	side, makerAmount, takerAmount, err := ob.getOrderAmounts(orderArgs.Side, orderArgs.Size, orderArgs.Price, rc)
	if err != nil {
		return nil, err
	}
	_, err = config.GetContractConfig(ob.Signer.GetChainID(), options.NegRisk)
	if err != nil {
		return nil, err
	}
	verifyingContract := model.CTFExchange
	if options.NegRisk {
		verifyingContract = model.NegRiskCTFExchange
	}
	taker := orderArgs.Taker
	if taker == "" {
		taker = constants.ZeroAddress
	}
	orderData := &model.OrderData{
		Maker:         ob.Funder,
		Taker:         taker,
		TokenId:       orderArgs.TokenID,
		MakerAmount:   fmt.Sprintf("%d", makerAmount),
		TakerAmount:   fmt.Sprintf("%d", takerAmount),
		Side:          side,
		FeeRateBps:    fmt.Sprintf("%d", orderArgs.FeeRateBps),
		Nonce:         fmt.Sprintf("%d", orderArgs.Nonce),
		Signer:        ob.Signer.Address(),
		Expiration:    fmt.Sprintf("%d", orderArgs.Expiration),
		SignatureType: model.SignatureType(ob.SigType),
	}
	return ob.exchangeBuilder.BuildSignedOrder(ob.Signer.Key(), orderData, verifyingContract)
}

// CreateMarketOrder builds and signs a market order (expiration 0)
func (ob *OrderBuilder) CreateMarketOrder(orderArgs *types.MarketOrderArgs, options *types.CreateOrderOptions) (*model.SignedOrder, error) {
	rc := RoundingConfig[options.TickSize]
	side, makerAmount, takerAmount, err := ob.getMarketOrderAmounts(orderArgs.Side, orderArgs.Amount, orderArgs.Price, rc)
	if err != nil {
		return nil, err
	}
	_, err = config.GetContractConfig(ob.Signer.GetChainID(), options.NegRisk)
	if err != nil {
		return nil, err
	}
	verifyingContract := model.CTFExchange
	if options.NegRisk {
		verifyingContract = model.NegRiskCTFExchange
	}
	taker := orderArgs.Taker
	if taker == "" {
		taker = constants.ZeroAddress
	}
	orderData := &model.OrderData{
		Maker:         ob.Funder,
		Taker:         taker,
		TokenId:       orderArgs.TokenID,
		MakerAmount:   fmt.Sprintf("%d", makerAmount),
		TakerAmount:   fmt.Sprintf("%d", takerAmount),
		Side:          side,
		FeeRateBps:    fmt.Sprintf("%d", orderArgs.FeeRateBps),
		Nonce:         fmt.Sprintf("%d", orderArgs.Nonce),
		Signer:        ob.Signer.Address(),
		Expiration:    "0",
		SignatureType: model.SignatureType(ob.SigType),
	}
	return ob.exchangeBuilder.BuildSignedOrder(ob.Signer.Key(), orderData, verifyingContract)
}

// CalculateBuyMarketPrice returns the effective price for a buy market order of amount_to_match
func (ob *OrderBuilder) CalculateBuyMarketPrice(asks []types.OrderSummary, amountToMatch float64, orderType types.OrderType) (float64, error) {
	if len(asks) == 0 {
		return 0, fmt.Errorf("no match")
	}
	sum := 0.0
	for i := len(asks) - 1; i >= 0; i-- {
		p := asks[i]
		sz, _ := strconv.ParseFloat(p.Size, 64)
		pr, _ := strconv.ParseFloat(p.Price, 64)
		sum += sz * pr
		if sum >= amountToMatch {
			return pr, nil
		}
	}
	if orderType == types.OrderTypeFOK {
		return 0, fmt.Errorf("no match")
	}
	pr, _ := strconv.ParseFloat(asks[0].Price, 64)
	return pr, nil
}

// CalculateSellMarketPrice returns the effective price for a sell market order of amount_to_match (shares)
func (ob *OrderBuilder) CalculateSellMarketPrice(bids []types.OrderSummary, amountToMatch float64, orderType types.OrderType) (float64, error) {
	if len(bids) == 0 {
		return 0, fmt.Errorf("no match")
	}
	sum := 0.0
	for i := len(bids) - 1; i >= 0; i-- {
		p := bids[i]
		sz, _ := strconv.ParseFloat(p.Size, 64)
		sum += sz
		if sum >= amountToMatch {
			pr, _ := strconv.ParseFloat(p.Price, 64)
			return pr, nil
		}
	}
	if orderType == types.OrderTypeFOK {
		return 0, fmt.Errorf("no match")
	}
	pr, _ := strconv.ParseFloat(bids[0].Price, 64)
	return pr, nil
}
