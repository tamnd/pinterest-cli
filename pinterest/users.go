package pinterest

import (
	"context"
	"encoding/json"
	"strings"
)

// users.go reads a public profile and its contents. The profile itself comes
// from the page bootstrap; the saved pins and the boards come from the resource
// API keyed by username.

// User fetches one profile by username (a leading @ or a profile URL are
// accepted).
func (c *Client) User(ctx context.Context, name string) (*User, error) {
	username := userName(name)
	html, err := c.page(ctx, "/"+username+"/")
	if err != nil {
		return nil, err
	}
	st, err := bootstrap(html)
	if err != nil {
		return nil, ErrNotFound
	}
	u := pickUser(st, username)
	if u == nil {
		return nil, ErrNotFound
	}
	return u, nil
}

// UserPins returns a user's saved pins, up to limit.
func (c *Client) UserPins(ctx context.Context, name string, limit int) ([]*Pin, error) {
	username := userName(name)
	source := "/" + username + "/_saved/"
	return pinFeed(limit, func(bookmark string) ([]rawPin, string, error) {
		opts := map[string]any{
			"username":      username,
			"page_size":     defaultPageSize,
			"field_set_key": "react_grid_pin",
		}
		if bookmark != "" {
			opts["bookmarks"] = []string{bookmark}
		}
		data, next, err := c.resource(ctx, "UserFeedResource", source, opts)
		if err != nil {
			return nil, "", err
		}
		return decodePins(data), next, nil
	})
}

// UserBoards returns a user's public boards, up to limit.
func (c *Client) UserBoards(ctx context.Context, name string, limit int) ([]*Board, error) {
	username := userName(name)
	source := "/" + username + "/boards/"
	var out []*Board
	seen := map[string]bool{}
	bookmark := ""
	for {
		opts := map[string]any{
			"username":       username,
			"field_set_key":  "profile_grid_item",
			"filter_stories": false,
		}
		if bookmark != "" {
			opts["bookmarks"] = []string{bookmark}
		}
		data, next, err := c.resource(ctx, "BoardsResource", source, opts)
		if err != nil {
			if len(out) > 0 {
				return out, nil
			}
			return nil, err
		}
		var raws []rawBoard
		if err := json.Unmarshal(data, &raws); err != nil {
			return nil, err
		}
		for i := range raws {
			b := boardFromRaw(&raws[i])
			if b == nil || seen[b.ID] {
				continue
			}
			seen[b.ID] = true
			out = append(out, b)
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

// pickUser chooses the profile in the bootstrap state whose username matches.
// When only one user is present it is returned regardless.
func pickUser(st *reduxState, username string) *User {
	want := strings.ToLower(username)
	var only *rawUser
	count := 0
	for id := range st.Users {
		r := st.Users[id]
		count++
		ru := r
		only = &ru
		if strings.ToLower(r.Username) == want {
			return userFromRaw(&ru)
		}
	}
	if count == 1 {
		return userFromRaw(only)
	}
	return nil
}

// userName strips a leading @ and reduces a profile URL to its handle.
func userName(name string) string {
	name = strings.TrimSpace(name)
	name = strings.TrimPrefix(name, "@")
	if i := strings.Index(name, "://"); i >= 0 {
		rest := name[i+3:]
		if s := strings.IndexByte(rest, '/'); s >= 0 {
			name = rest[s+1:]
		}
	}
	return strings.Trim(name, "/")
}
