package rfq

import (
	"strconv"
	"strings"
)

const (
	CollateralTokenDecimals  = 6
	ConditionalTokenDecimals = 6
)

// ParseUnits converts a decimal string to smallest units (e.g. "1.5" with 6 decimals -> 1500000)
func ParseUnits(value string, decimals int) int64 {
	if idx := strings.Index(value, "."); idx >= 0 {
		integerPart := value[:idx]
		decimalPart := value[idx+1:]
		if len(decimalPart) > decimals {
			decimalPart = decimalPart[:decimals]
		}
		for len(decimalPart) < decimals {
			decimalPart += "0"
		}
		s := integerPart + decimalPart
		n, _ := strconv.ParseInt(s, 10, 64)
		return n
	}
	n, _ := strconv.ParseInt(value, 10, 64)
	for i := 0; i < decimals; i++ {
		n *= 10
	}
	return n
}

// BuildRfqRequestsQueryParams returns URL query params for GET RFQ requests
func BuildRfqRequestsQueryParams(params *GetRfqRequestsParams) string {
	if params == nil {
		return ""
	}
	var pairs []string
	add := func(k, v string) {
		if v != "" {
			pairs = append(pairs, k+"="+v)
		}
	}
	if params.State != "" {
		add("state", params.State)
	}
	if params.SizeMin != nil {
		add("sizeMin", strconv.FormatFloat(*params.SizeMin, 'f', -1, 64))
	}
	if params.SizeMax != nil {
		add("sizeMax", strconv.FormatFloat(*params.SizeMax, 'f', -1, 64))
	}
	if params.SizeUsdcMin != nil {
		add("sizeUsdcMin", strconv.FormatFloat(*params.SizeUsdcMin, 'f', -1, 64))
	}
	if params.SizeUsdcMax != nil {
		add("sizeUsdcMax", strconv.FormatFloat(*params.SizeUsdcMax, 'f', -1, 64))
	}
	if params.PriceMin != nil {
		add("priceMin", strconv.FormatFloat(*params.PriceMin, 'f', -1, 64))
	}
	if params.PriceMax != nil {
		add("priceMax", strconv.FormatFloat(*params.PriceMax, 'f', -1, 64))
	}
	if params.SortBy != "" {
		add("sortBy", params.SortBy)
	}
	if params.SortDir != "" {
		add("sortDir", params.SortDir)
	}
	if params.Limit != nil {
		add("limit", strconv.Itoa(*params.Limit))
	}
	if params.Offset != "" {
		add("offset", params.Offset)
	}
	for _, id := range params.RequestIDs {
		pairs = append(pairs, "requestIds="+id)
	}
	for _, m := range params.Markets {
		pairs = append(pairs, "markets="+m)
	}
	return strings.Join(pairs, "&")
}

// BuildRfqQuotesQueryParams returns URL query params for GET RFQ quotes
func BuildRfqQuotesQueryParams(params *GetRfqQuotesParams) string {
	if params == nil {
		return ""
	}
	var pairs []string
	add := func(k, v string) {
		if v != "" {
			pairs = append(pairs, k+"="+v)
		}
	}
	if params.State != "" {
		add("state", params.State)
	}
	if params.SizeMin != nil {
		add("sizeMin", strconv.FormatFloat(*params.SizeMin, 'f', -1, 64))
	}
	if params.SizeMax != nil {
		add("sizeMax", strconv.FormatFloat(*params.SizeMax, 'f', -1, 64))
	}
	if params.SizeUsdcMin != nil {
		add("sizeUsdcMin", strconv.FormatFloat(*params.SizeUsdcMin, 'f', -1, 64))
	}
	if params.SizeUsdcMax != nil {
		add("sizeUsdcMax", strconv.FormatFloat(*params.SizeUsdcMax, 'f', -1, 64))
	}
	if params.PriceMin != nil {
		add("priceMin", strconv.FormatFloat(*params.PriceMin, 'f', -1, 64))
	}
	if params.PriceMax != nil {
		add("priceMax", strconv.FormatFloat(*params.PriceMax, 'f', -1, 64))
	}
	if params.SortBy != "" {
		add("sortBy", params.SortBy)
	}
	if params.SortDir != "" {
		add("sortDir", params.SortDir)
	}
	if params.Limit != nil {
		add("limit", strconv.Itoa(*params.Limit))
	}
	if params.Offset != "" {
		add("offset", params.Offset)
	}
	for _, id := range params.QuoteIDs {
		pairs = append(pairs, "quoteIds="+id)
	}
	for _, id := range params.RequestIDs {
		pairs = append(pairs, "requestIds="+id)
	}
	for _, m := range params.Markets {
		pairs = append(pairs, "markets="+m)
	}
	return strings.Join(pairs, "&")
}
