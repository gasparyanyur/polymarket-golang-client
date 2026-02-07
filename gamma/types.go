package gamma

import (
	"encoding/json"
	"strconv"
	"strings"
)

// OutcomePrices parses API values as strings (handles []string, []float64, or string).
type OutcomePrices []string

// UnmarshalJSON accepts []string, []float64, or a single string from the API.
func (o *OutcomePrices) UnmarshalJSON(data []byte) error {
	var s []string
	if err := json.Unmarshal(data, &s); err == nil {
		*o = s
		return nil
	}
	var f []float64
	if err := json.Unmarshal(data, &f); err == nil {
		out := make([]string, len(f))
		for i, x := range f {
			out[i] = strconv.FormatFloat(x, 'f', -1, 64)
		}
		*o = out
		return nil
	}
	var single string
	if err := json.Unmarshal(data, &single); err != nil {
		return err
	}
	if single == "" {
		*o = nil
		return nil
	}
	*o = strings.Split(single, ",")
	return nil
}

// Tag is a Gamma API tag (e.g. "15M", "crypto").
type Tag struct {
	ID    TagID  `json:"id"`
	Slug  string `json:"slug"`
	Label string `json:"label"`
}

// TagID parses id from API (int or string).
type TagID int

// UnmarshalJSON accepts int or string from the API.
func (t *TagID) UnmarshalJSON(data []byte) error {
	var i int
	if err := json.Unmarshal(data, &i); err == nil {
		*t = TagID(i)
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	var v int
	for _, c := range s {
		if c >= '0' && c <= '9' {
			v = v*10 + int(c-'0')
		}
	}
	*t = TagID(v)
	return nil
}

// CLOBTokenIDs parses API values (handles []string or single string).
type CLOBTokenIDs []string

// UnmarshalJSON accepts []string or a single string from the API.
func (c *CLOBTokenIDs) UnmarshalJSON(data []byte) error {
	var s []string
	if err := json.Unmarshal(data, &s); err == nil {
		*c = s
		return nil
	}
	var single string
	if err := json.Unmarshal(data, &single); err != nil {
		return err
	}
	if single == "" {
		*c = nil
		return nil
	}
	*c = []string{single}
	return nil
}

// Outcomes parses API values as strings (handles []string or single string).
type Outcomes []string

// UnmarshalJSON accepts []string or a single string from the API.
func (o *Outcomes) UnmarshalJSON(data []byte) error {
	var s []string
	if err := json.Unmarshal(data, &s); err == nil {
		*o = s
		return nil
	}
	var single string
	if err := json.Unmarshal(data, &single); err != nil {
		return err
	}
	if single == "" {
		*o = nil
		return nil
	}
	*o = strings.Split(single, ",")
	return nil
}

// Market is a Gamma API market (tradable market with condition_id, clob token ids, etc.).
type Market struct {
	ConditionID    string        `json:"condition_id"`
	Question       string        `json:"question"`
	Slug           string        `json:"slug"`
	CLOBTokenIDs   CLOBTokenIDs  `json:"clobTokenIds"`
	Outcomes       Outcomes      `json:"outcomes"`
	OutcomePrices  OutcomePrices `json:"outcomePrices"`
	Volume         float64  `json:"volume"`
	Volume24hr     float64  `json:"volume24hr"`
	EndDateIso     string   `json:"end_date_iso"`
	Active         bool     `json:"active"`
	Closed         bool     `json:"closed"`
	MarketSlug     string   `json:"market_slug"`
	GroupItemTitle string   `json:"groupItemTitle"`
}

// Event is a Gamma API event (contains markets).
type Event struct {
	ID      EventID  `json:"id"`
	Slug    string   `json:"slug"`
	Title   string   `json:"title"`
	Markets []Market `json:"markets"`
}

// EventID parses id from API (int or string).
type EventID int

// UnmarshalJSON accepts int or string from the API.
func (e *EventID) UnmarshalJSON(data []byte) error {
	var i int
	if err := json.Unmarshal(data, &i); err == nil {
		*e = EventID(i)
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	var v int
	for _, c := range s {
		if c >= '0' && c <= '9' {
			v = v*10 + int(c-'0')
		}
	}
	*e = EventID(v)
	return nil
}

// Series is a Gamma API series.
type Series struct {
	ID    int    `json:"id"`
	Slug  string `json:"slug"`
	Title string `json:"title"`
}
