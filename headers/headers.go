package headers

import (
	"encoding/json"
	"strconv"
	"time"

	"github.com/gasparyanyur/polymarket-golang-client/signer"
	"github.com/gasparyanyur/polymarket-golang-client/signing"
	"github.com/gasparyanyur/polymarket-golang-client/types"
)

const (
	PolyAddress    = "POLY_ADDRESS"
	PolySignature  = "POLY_SIGNATURE"
	PolyTimestamp  = "POLY_TIMESTAMP"
	PolyNonce      = "POLY_NONCE"
	PolyAPIKey     = "POLY_API_KEY"
	PolyPassphrase = "POLY_PASSPHRASE"
)

// CreateLevel1Headers creates L1 auth headers (EIP-712 signed timestamp + nonce)
func CreateLevel1Headers(s *signer.Signer, nonce *int) map[string]string {
	timestamp := time.Now().Unix()
	n := 0
	if nonce != nil {
		n = *nonce
	}
	sig, err := signing.SignClobAuthMessage(s, timestamp, n)
	if err != nil {
		return nil
	}
	return map[string]string{
		PolyAddress:   s.Address(),
		PolySignature: sig,
		PolyTimestamp: strconv.FormatInt(timestamp, 10),
		PolyNonce:     strconv.Itoa(n),
	}
}

// CreateLevel2Headers creates L2 auth headers (HMAC of method + path + body)
func CreateLevel2Headers(s *signer.Signer, creds *types.ApiCreds, args *types.RequestArgs) map[string]string {
	timestamp := time.Now().Unix()
	tsStr := strconv.FormatInt(timestamp, 10)
	body := args.SerializedBody
	if body == "" && args.Body != nil {
		b, err := json.Marshal(args.Body)
		if err == nil {
			body = string(b)
		}
	}
	hmacSig := signing.BuildHMACSignature(creds.APISecret, tsStr, args.Method, args.RequestPath, body)
	return map[string]string{
		PolyAddress:    s.Address(),
		PolySignature:  hmacSig,
		PolyTimestamp:  tsStr,
		PolyAPIKey:     creds.APIKey,
		PolyPassphrase: creds.APIPassphrase,
	}
}

// EnrichL2HeadersWithBuilderHeaders merges builder headers into L2 headers
func EnrichL2HeadersWithBuilderHeaders(l2Headers, builderHeaders map[string]string) map[string]string {
	out := make(map[string]string)
	for k, v := range l2Headers {
		out[k] = v
	}
	for k, v := range builderHeaders {
		out[k] = v
	}
	return out
}
