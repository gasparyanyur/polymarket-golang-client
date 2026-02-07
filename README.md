# go-clob-client

Go implementation of the [Polymarket CLOB](https://github.com/Polymarket/py-clob-client) API client, mirroring the Python `py-clob-client` package.

## Features

- **Auth levels**: L0 (read-only), L1 (key + sign), L2 (key + API creds)
- **Orders**: Create/sign limit and market orders, post, cancel, batch cancel
- **Markets**: Order books, midpoints, prices, spreads, tick size, neg-risk, fee rate
- **Account**: API keys, readonly keys, balance/allowance, notifications, trades, open orders
- **RFQ**: Create/cancel requests and quotes, accept quote, approve order, config

## Installation

```bash
go get go-clob-client
```

Requires [go-order-utils](https://github.com/Polymarket/go-order-utils) for order building and signing.

## Quick start

```go
package main

import (
	"fmt"
	"go-clob-client/client"
	"go-clob-client/types"
)

func main() {
	host := "https://clob.polymarket.com"
	chainID := 80002 // AMOY
	key := "0x..."
	creds := &types.ApiCreds{
		APIKey:        "your-api-key",
		APISecret:     "your-secret",
		APIPassphrase: "your-passphrase",
	}

	c, err := client.NewClobClient(host, &chainID, &key, creds, nil, nil)
	if err != nil {
		panic(err)
	}

	// Health
	_, _ = c.GetOK()
	_, _ = c.GetServerTime()

	// Order book
	book, _ := c.GetOrderBook("token-id")
	fmt.Println(book)

	// Create and post a limit order
	orderArgs := &types.OrderArgs{
		TokenID: "token-id",
		Price:   0.5,
		Size:    100,
		Side:    "BUY",
	}
	signed, err := c.CreateOrder(orderArgs, nil)
	if err != nil {
		panic(err)
	}
	res, err := c.PostOrder(signed, types.OrderTypeGTC, false)
	fmt.Println(res)
}
```

## RFQ

Use the RFQ client with the same `ClobClient`:

```go
import "go-clob-client/rfq"

rfqClient := rfq.NewClient(c)
resp, err := rfqClient.CreateRfqRequest(&rfq.RfqUserRequest{
	TokenID: "token-id",
	Price:   0.5,
	Side:    "BUY",
	Size:    100,
}, nil)
```

## Gamma API: Crypto 15m (and other) markets

Market metadata (tags, events, series) comes from the **Gamma API**, not the CLOB. Use the `gamma` package to list Crypto 15m markets, then use CLOB token IDs to trade:

```go
import "go-clob-client/gamma"

gammaClient := gamma.NewClient(gamma.DefaultGammaHost)

// Get all Crypto 15m markets (short-term crypto price markets)
markets, err := gammaClient.GetCrypto15mMarkets(50)
if err != nil {
    log.Fatal(err)
}
// Each market has "clobTokenIds", "conditionId", "question", etc.
// Use clobTokenIds with the CLOB client for order book / trading.
```

Other options:

- `GetTags()` — list tags; find `id` for a tag to use with `GetMarkets(&gamma.MarketsOptions{TagID: id, Closed: &closed})`
- `GetEvents(&gamma.EventsOptions{TagSlug: "crypto-15m", Closed: &closed, Limit: 100})` — events (with nested markets)
- `GetEventBySlug("crypto-15m")` — single event by slug
- `GetMarkets(opts)` — markets with tag/slug/closed filters

## Package layout

- `client`: main `ClobClient`, order posting, markets, account
- `gamma`: Gamma API client for market discovery (tags, events, Crypto 15m)
- `rfq`: RFQ client (`rfq.NewClient(clobClient)`)
- `types`: `ApiCreds`, `OrderArgs`, `MarketOrderArgs`, `OrderType`, etc.
- `constants`, `endpoints`, `config`, `signer`, `signing`, `headers`, `httputil`, `orderbuilder`, `utils`

## Comparison with py-clob-client

| Python                    | Go                          |
|---------------------------|-----------------------------|
| `ClobClient(host, ...)`   | `client.NewClobClient(...)` |
| `client.rfq`              | `rfq.NewClient(c)`          |
| `OrderType.GTC`           | `types.OrderTypeGTC`        |
| `ApiCreds(...)`           | `&types.ApiCreds{...}`      |
