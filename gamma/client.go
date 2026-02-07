package gamma

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const (
	DefaultGammaHost = "https://gamma-api.polymarket.com"
	Crypto15mTagSlug = "15M"
)

// Client calls the Polymarket Gamma API (markets, events, tags, series).
type Client struct {
	Host   string
	client *http.Client
}

// NewClient returns a Gamma API client.
func NewClient(host string) *Client {
	if host == "" {
		host = DefaultGammaHost
	}
	host = strings.TrimSuffix(host, "/")
	return &Client{Host: host, client: &http.Client{}}
}

// MarketsOptions are query parameters for GET /markets.
type MarketsOptions struct {
	Limit        int
	Offset       int
	TagID        int
	Slug         []string
	Closed       *bool
	Order        string
	Ascending    bool
	ConditionIDs []string
	CLOBTokenIDs []string
}

// EventsOptions are query parameters for GET /events.
type EventsOptions struct {
	Limit      int
	Offset     int
	TagID      int
	TagSlug    string
	Slug       string
	Closed     *bool
	Order      string
	Ascending  bool
	SeriesSlug string
}

func (c *Client) get(path string, params url.Values) ([]byte, error) {
	u := c.Host + path
	if len(params) > 0 {
		u += "?" + params.Encode()
	}
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("gamma API %s: %s", resp.Status, string(body))
	}
	return body, nil
}

// GetTags returns all tags.
func (c *Client) GetTags() ([]Tag, error) {
	body, err := c.get("/tags", nil)
	if err != nil {
		return nil, err
	}
	var out []Tag
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetMarkets returns markets with optional filters.
func (c *Client) GetMarkets(opts *MarketsOptions) ([]Market, error) {
	params := url.Values{}
	if opts != nil {
		if opts.Limit > 0 {
			params.Set("limit", strconv.Itoa(opts.Limit))
		}
		if opts.Offset > 0 {
			params.Set("offset", strconv.Itoa(opts.Offset))
		}
		if opts.TagID > 0 {
			params.Set("tag_id", strconv.Itoa(opts.TagID))
		}
		for _, s := range opts.Slug {
			params.Add("slug", s)
		}
		if opts.Closed != nil {
			params.Set("closed", strconv.FormatBool(*opts.Closed))
		}
		if opts.Order != "" {
			params.Set("order", opts.Order)
		}
		params.Set("ascending", strconv.FormatBool(opts.Ascending))
		for _, id := range opts.ConditionIDs {
			params.Add("condition_ids", id)
		}
		for _, id := range opts.CLOBTokenIDs {
			params.Add("clob_token_ids", id)
		}
	}
	body, err := c.get("/markets", params)
	if err != nil {
		return nil, err
	}
	var out []Market
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetEvents returns events with optional filters.
func (c *Client) GetEvents(opts *EventsOptions) ([]Event, error) {
	params := url.Values{}
	if opts != nil {
		if opts.Limit > 0 {
			params.Set("limit", strconv.Itoa(opts.Limit))
		}
		if opts.Offset > 0 {
			params.Set("offset", strconv.Itoa(opts.Offset))
		}
		if opts.TagID > 0 {
			params.Set("tag_id", strconv.Itoa(opts.TagID))
		}
		if opts.Closed != nil {
			params.Set("closed", strconv.FormatBool(*opts.Closed))
		}
		if opts.Order != "" {
			params.Set("order", opts.Order)
		}
		params.Set("ascending", strconv.FormatBool(opts.Ascending))
		if opts.TagSlug != "" {
			params.Set("tag_slug", opts.TagSlug)
		}
		if opts.SeriesSlug != "" {
			params.Set("series_slug", opts.SeriesSlug)
		}
	}
	body, err := c.get("/events", params)
	if err != nil {
		return nil, err
	}

	var out []Event
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetEventBySlug returns a single event by slug.
func (c *Client) GetEventBySlug(slug string) (*Event, error) {
	body, err := c.get("/events/slug/"+url.PathEscape(slug), nil)
	if err != nil {
		return nil, err
	}
	var out Event
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetSeries returns series list.
func (c *Client) GetSeries(limit int, closed *bool) ([]Series, error) {
	params := url.Values{}
	if limit > 0 {
		params.Set("limit", strconv.Itoa(limit))
	}
	if closed != nil {
		params.Set("closed", strconv.FormatBool(*closed))
	}
	body, err := c.get("/series", params)
	if err != nil {
		return nil, err
	}
	var out []Series
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetCrypto15mMarkets returns markets for https://polymarket.com/crypto/15M.
func (c *Client) GetCrypto15mMarkets(limit int) ([]Market, error) {
	if limit <= 0 {
		limit = 100
	}
	closed := false

	opts := &EventsOptions{
		Limit:     limit,
		Closed:    &closed,
		Order:     "id",
		Ascending: false,
		Slug:      "15M,crypto",
	}
	events, err := c.GetEvents(opts)
	if err != nil {
		return nil, err
	}
	markets := flattenMarketsFromEvents(events)
	if len(markets) > 0 {
		return markets, nil
	}

	//tags, err := c.GetTags()
	//if err != nil {
	//	return nil, err
	//}
	//for _, t := range tags {
	//	if t.Slug == "15M" || t.Slug == "15m" {
	//		return c.GetMarkets(&MarketsOptions{
	//			Limit:  limit,
	//			TagID:  int(t.ID),
	//			Closed: &closed,
	//		})
	//	}
	//}

	return []Market{}, nil
}

func flattenMarketsFromEvents(events []Event) []Market {
	var markets []Market
	for _, ev := range events {
		markets = append(markets, ev.Markets...)
	}
	return markets
}

// GetCrypto15mMarketsByTag returns markets filtered by tag_id.
func (c *Client) GetCrypto15mMarketsByTag(tagID int, limit int) ([]Market, error) {
	closed := false
	if limit <= 0 {
		limit = 100
	}
	return c.GetMarkets(&MarketsOptions{
		Limit:  limit,
		TagID:  tagID,
		Closed: &closed,
	})
}
