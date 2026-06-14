package pinterest

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

// The resource API is one endpoint shape reused for every paginated read:
//
//	GET /resource/<Name>Resource/get/?source_url=<path>&data=<json>&_=<millis>
//
// source_url is the page a browser would be on, data carries the request as
// {"options": {...}, "context": {}}, and _ is a cache buster. The reply is always
// wrapped in a resource_response envelope that holds the payload and the next
// bookmark.

// resourceURL builds the GET URL for one resource call.
func resourceURL(name, sourceURL string, options map[string]any) string {
	payload, _ := json.Marshal(map[string]any{
		"options": options,
		"context": map[string]any{},
	})
	q := url.Values{}
	q.Set("source_url", sourceURL)
	q.Set("data", string(payload))
	q.Set("_", strconv.FormatInt(time.Now().UnixMilli(), 10))
	return BaseURL + "/resource/" + name + "/get/?" + q.Encode()
}

// resourceEnvelope is the outer shape of every resource reply.
type resourceEnvelope struct {
	ResourceResponse struct {
		Data     json.RawMessage `json:"data"`
		Bookmark string          `json:"bookmark"`
		Status   string          `json:"status"`
		Error    json.RawMessage `json:"error"`
	} `json:"resource_response"`
}

// resource warms the session, calls one resource, and returns the raw data
// payload plus the bookmark for the next page. The caller decodes the payload,
// whose shape depends on the resource (an object for a pin, an array for a feed,
// an object with a results array for search).
func (c *Client) resource(ctx context.Context, name, sourceURL string, options map[string]any) (json.RawMessage, string, error) {
	if err := c.warmup(ctx); err != nil {
		return nil, "", err
	}
	u := resourceURL(name, sourceURL, options)
	body, err := c.fetch(ctx, u, true, BaseURL+sourceURL)
	if err != nil {
		return nil, "", err
	}
	var env resourceEnvelope
	if err := json.Unmarshal(body, &env); err != nil {
		return nil, "", fmt.Errorf("decode %s: %w", name, err)
	}
	if len(env.ResourceResponse.Data) == 0 || string(env.ResourceResponse.Data) == "null" {
		return nil, "", ErrNotFound
	}
	return env.ResourceResponse.Data, env.ResourceResponse.Bookmark, nil
}

// pinFeed runs a paginated pin feed to completion or to limit, whichever comes
// first. fetchPage fetches one page given a bookmark and returns the raw pins
// and the next bookmark. A hard error after some pins are gathered returns the
// pins collected so far together with the error, so a throttle midway still
// yields a usable result.
func pinFeed(limit int, fetchPage func(bookmark string) ([]rawPin, string, error)) ([]*Pin, error) {
	var out []*Pin
	seen := map[string]bool{}
	bookmark := ""
	for {
		raws, next, err := fetchPage(bookmark)
		if err != nil {
			if len(out) > 0 {
				return out, nil
			}
			return nil, err
		}
		for i := range raws {
			p := pinFromRaw(&raws[i])
			if p == nil || p.ID == "" || seen[p.ID] {
				continue
			}
			seen[p.ID] = true
			out = append(out, p)
			if limit > 0 && len(out) >= limit {
				return out, nil
			}
		}
		if isEndBookmark(next) || len(raws) == 0 {
			return out, nil
		}
		bookmark = next
	}
}
