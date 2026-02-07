package httputil

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/gasparyanyur/polymarket-golang-client/types"
)

const userAgent = "go_clob_client"

// RequestBytes performs an HTTP request and returns raw body bytes.
func RequestBytes(method, endpoint string, headers map[string]string, body []byte) ([]byte, error) {
	var bodyReader io.Reader
	if len(body) > 0 {
		bodyReader = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, endpoint, bodyReader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("Content-Type", "application/json")
	if method == http.MethodGet {
		req.Header.Set("Accept-Encoding", "gzip")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, &PolyAPIError{Message: "request failed: " + err.Error()}
	}
	defer resp.Body.Close()
	var reader io.Reader = resp.Body
	if resp.Header.Get("Content-Encoding") == "gzip" {
		gz, err := gzip.NewReader(resp.Body)
		if err != nil {
			return nil, err
		}
		defer gz.Close()
		reader = gz
	}
	bodyBytes, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, &PolyAPIError{StatusCode: resp.StatusCode, Message: string(bodyBytes)}
	}
	return bodyBytes, nil
}

// GetBytes runs a GET request and returns raw body.
func GetBytes(endpoint string, headers map[string]string) ([]byte, error) {
	return RequestBytes(http.MethodGet, endpoint, headers, nil)
}

// PostBytes runs a POST request with serialized body.
func PostBytes(endpoint string, headers map[string]string, body []byte) ([]byte, error) {
	return RequestBytes(http.MethodPost, endpoint, headers, body)
}

// DeleteBytes runs a DELETE request with optional serialized body.
func DeleteBytes(endpoint string, headers map[string]string, body []byte) ([]byte, error) {
	return RequestBytes(http.MethodDelete, endpoint, headers, body)
}

// Get runs GET and returns body bytes (use json.Unmarshal for typed results).
func Get(endpoint string, headers map[string]string) ([]byte, error) {
	return GetBytes(endpoint, headers)
}

// Post runs POST with body (data marshaled if serialized empty).
func Post(endpoint string, headers map[string]string, data interface{}, serialized string) ([]byte, error) {
	body, err := marshalBody(data, serialized)
	if err != nil {
		return nil, err
	}
	return PostBytes(endpoint, headers, body)
}

// Delete runs DELETE with body (data marshaled if serialized empty).
func Delete(endpoint string, headers map[string]string, data interface{}, serialized string) ([]byte, error) {
	body, err := marshalBody(data, serialized)
	if err != nil {
		return nil, err
	}
	return DeleteBytes(endpoint, headers, body)
}

func marshalBody(data interface{}, serialized string) ([]byte, error) {
	if serialized != "" {
		return []byte(serialized), nil
	}
	if data != nil {
		return json.Marshal(data)
	}
	return nil, nil
}

func buildQueryParam(u string, param, val string) string {
	if len(u) > 0 && u[len(u)-1] == '?' {
		return u + url.QueryEscape(param) + "=" + url.QueryEscape(val)
	}
	if strings.Contains(u, "?") {
		return u + "&" + url.QueryEscape(param) + "=" + url.QueryEscape(val)
	}
	return u + "?" + url.QueryEscape(param) + "=" + url.QueryEscape(val)
}

// AddQueryTradeParams appends trade filter params and next_cursor to URL
func AddQueryTradeParams(baseURL string, params *types.TradeParams, nextCursor string) string {
	if nextCursor == "" {
		nextCursor = "MA=="
	}
	hasQuery := nextCursor != "" || (params != nil && (params.Market != "" || params.AssetID != "" || params.After != 0 || params.Before != 0 || params.MakerAddress != "" || params.ID != ""))
	if !hasQuery {
		return baseURL
	}
	url := baseURL + "?"
	if params != nil {
		if params.Market != "" {
			url = buildQueryParam(url, "market", params.Market)
		}
		if params.AssetID != "" {
			url = buildQueryParam(url, "asset_id", params.AssetID)
		}
		if params.After != 0 {
			url = buildQueryParam(url, "after", fmt.Sprint(params.After))
		}
		if params.Before != 0 {
			url = buildQueryParam(url, "before", fmt.Sprint(params.Before))
		}
		if params.MakerAddress != "" {
			url = buildQueryParam(url, "maker_address", params.MakerAddress)
		}
		if params.ID != "" {
			url = buildQueryParam(url, "id", params.ID)
		}
	}
	if nextCursor != "" {
		url = buildQueryParam(url, "next_cursor", nextCursor)
	}
	return url
}

// AddQueryOpenOrdersParams appends open order filter params and next_cursor
func AddQueryOpenOrdersParams(baseURL string, params *types.OpenOrderParams, nextCursor string) string {
	if nextCursor == "" {
		nextCursor = "MA=="
	}
	hasQuery := nextCursor != "" || (params != nil && (params.Market != "" || params.AssetID != "" || params.ID != ""))
	if !hasQuery {
		return baseURL
	}
	url := baseURL + "?"
	if params != nil {
		if params.Market != "" {
			url = buildQueryParam(url, "market", params.Market)
		}
		if params.AssetID != "" {
			url = buildQueryParam(url, "asset_id", params.AssetID)
		}
		if params.ID != "" {
			url = buildQueryParam(url, "id", params.ID)
		}
	}
	if nextCursor != "" {
		url = buildQueryParam(url, "next_cursor", nextCursor)
	}
	return url
}

// DropNotificationsQueryParams appends ids to URL
func DropNotificationsQueryParams(baseURL string, params *types.DropNotificationParams) string {
	if params == nil || len(params.IDs) == 0 {
		return baseURL
	}
	return baseURL + "?ids=" + url.QueryEscape(strings.Join(params.IDs, ","))
}

// AddBalanceAllowanceParamsToURL appends balance/allowance query params
func AddBalanceAllowanceParamsToURL(baseURL string, params *types.BalanceAllowanceParams) string {
	if params == nil {
		return baseURL
	}
	var pairs []string
	if params.AssetType != "" {
		pairs = append(pairs, url.QueryEscape("asset_type")+"="+url.QueryEscape(string(params.AssetType)))
	}
	if params.TokenID != "" {
		pairs = append(pairs, url.QueryEscape("token_id")+"="+url.QueryEscape(params.TokenID))
	}
	if params.SignatureType >= 0 {
		pairs = append(pairs, url.QueryEscape("signature_type")+"="+url.QueryEscape(fmt.Sprint(params.SignatureType)))
	}
	if len(pairs) == 0 {
		return baseURL
	}
	return baseURL + "?" + strings.Join(pairs, "&")
}

// AddOrderScoringParamsToURL appends order_id for order scoring check
func AddOrderScoringParamsToURL(baseURL string, params *types.OrderScoringParams) string {
	if params == nil || params.OrderID == "" {
		return baseURL
	}
	return baseURL + "?order_id=" + url.QueryEscape(params.OrderID)
}

// PolyAPIError represents an API error
type PolyAPIError struct {
	StatusCode int
	Message    string
}

func (e *PolyAPIError) Error() string {
	return fmt.Sprintf("PolyAPIException[status_code=%d, error_message=%s]", e.StatusCode, e.Message)
}
