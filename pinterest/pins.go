package pinterest

import (
	"context"
	"encoding/json"
	"net/url"
)

// pins.go holds the pin reads: a single pin, a search, the related feed under a
// pin, and a topic's feed. The three feeds share pinFeed for pagination and
// differ only in the resource they call and the options they send.

// GetPin fetches one pin by id. It uses the unauth field set, the same one a
// logged-out browser requests for a pin page.
func (c *Client) GetPin(ctx context.Context, pinID string) (*Pin, error) {
	source := "/pin/" + pinID + "/"
	data, _, err := c.resource(ctx, "PinResource", source, map[string]any{
		"id":            pinID,
		"field_set_key": "unauth_react_main_pin",
	})
	if err != nil {
		return nil, err
	}
	var raw rawPin
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	p := pinFromRaw(&raw)
	if p == nil {
		return nil, ErrNotFound
	}
	return p, nil
}

// Search returns pins matching query, up to limit (0 means as many as the feed
// yields). scope is fixed to pins: boards and users have their own commands.
func (c *Client) Search(ctx context.Context, query string, limit int) ([]*Pin, error) {
	source := "/search/pins/?q=" + url.QueryEscape(query) + "&rs=typed"
	return pinFeed(limit, func(bookmark string) ([]rawPin, string, error) {
		opts := map[string]any{
			"query":     query,
			"scope":     "pins",
			"rs":        "typed",
			"page_size": defaultPageSize,
		}
		if bookmark != "" {
			opts["bookmarks"] = []string{bookmark}
		}
		data, next, err := c.resource(ctx, "BaseSearchResource", source, opts)
		if err != nil {
			return nil, "", err
		}
		return decodePins(data), next, nil
	})
}

// Related returns the pins Pinterest recommends under a given pin, up to limit.
func (c *Client) Related(ctx context.Context, pinID string, limit int) ([]*Pin, error) {
	source := "/pin/" + pinID + "/"
	return pinFeed(limit, func(bookmark string) ([]rawPin, string, error) {
		opts := map[string]any{
			"pin_id":    pinID,
			"page_size": defaultPageSize,
		}
		if bookmark != "" {
			opts["bookmarks"] = []string{bookmark}
		}
		data, next, err := c.resource(ctx, "RelatedPinFeedResource", source, opts)
		if err != nil {
			return nil, "", err
		}
		return decodePins(data), next, nil
	})
}

// TopicFeed returns the pins under an interest slug ("home-decor"), up to limit.
func (c *Client) TopicFeed(ctx context.Context, slug string, limit int) ([]*Pin, error) {
	source := "/ideas/" + slug + "/"
	return pinFeed(limit, func(bookmark string) ([]rawPin, string, error) {
		opts := map[string]any{
			"interest_id":   slug,
			"page_size":     defaultPageSize,
			"field_set_key": "react_grid_pin",
		}
		if bookmark != "" {
			opts["bookmarks"] = []string{bookmark}
		}
		data, next, err := c.resource(ctx, "InterestFeedResource", source, opts)
		if err != nil {
			return nil, "", err
		}
		return decodePins(data), next, nil
	})
}

// decodePins reads a feed payload, which Pinterest serves either as a bare array
// of pins (board, related, topic feeds) or as an object with a results array
// (search). Anything that does not parse yields no pins rather than an error, so
// a stray placeholder cannot abort a page.
func decodePins(data json.RawMessage) []rawPin {
	var arr []rawPin
	if err := json.Unmarshal(data, &arr); err == nil {
		return arr
	}
	var obj struct {
		Results []rawPin `json:"results"`
		Data    []rawPin `json:"data"`
	}
	if err := json.Unmarshal(data, &obj); err == nil {
		if len(obj.Results) > 0 {
			return obj.Results
		}
		return obj.Data
	}
	return nil
}
