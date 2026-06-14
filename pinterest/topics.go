package pinterest

import (
	"context"
	"encoding/json"
)

// topics.go reads the trending interests, the seeds for `pin topic <slug>`. The
// list is a single resource call from the ideas landing page, not a feed, so it
// does not paginate.

// Trending returns the top interest topics, up to limit.
func (c *Client) Trending(ctx context.Context, limit int) ([]*Topic, error) {
	data, _, err := c.resource(ctx, "TopInterestsResource", "/ideas/", map[string]any{})
	if err != nil {
		return nil, err
	}
	var raws []rawTopic
	if err := json.Unmarshal(data, &raws); err != nil {
		return nil, err
	}
	out := make([]*Topic, 0, len(raws))
	for i := range raws {
		t := topicFromRaw(&raws[i])
		if t == nil {
			continue
		}
		out = append(out, t)
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out, nil
}
