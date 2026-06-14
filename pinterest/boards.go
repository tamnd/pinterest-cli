package pinterest

import (
	"context"
	"encoding/json"
	"strings"
)

// boards.go reads a board and its contents. Board metadata comes from the board
// page's bootstrap blob; the pins and sections come from the resource API, which
// needs the numeric board_id the metadata carries.

// Board fetches one board's metadata by reference (a full URL, a "user/slug"
// path, or "user", "slug").
func (c *Client) Board(ctx context.Context, ref string) (*Board, error) {
	path := boardPath(ref)
	html, err := c.page(ctx, path)
	if err != nil {
		return nil, err
	}
	st, err := bootstrap(html)
	if err != nil {
		return nil, ErrNotFound
	}
	b := pickBoard(st, path)
	if b == nil {
		return nil, ErrNotFound
	}
	return b, nil
}

// BoardPins returns a board's pins, up to limit.
func (c *Client) BoardPins(ctx context.Context, ref string, limit int) ([]*Pin, error) {
	b, err := c.Board(ctx, ref)
	if err != nil {
		return nil, err
	}
	source := boardPath(ref)
	return pinFeed(limit, func(bookmark string) ([]rawPin, string, error) {
		opts := map[string]any{
			"board_id":      b.ID,
			"page_size":     defaultPageSize,
			"field_set_key": "react_grid_pin",
		}
		if bookmark != "" {
			opts["bookmarks"] = []string{bookmark}
		}
		data, next, err := c.resource(ctx, "BoardFeedResource", source, opts)
		if err != nil {
			return nil, "", err
		}
		return decodePins(data), next, nil
	})
}

// BoardSections returns a board's sections. A board with no sections yields an
// empty slice and no error.
func (c *Client) BoardSections(ctx context.Context, ref string) ([]*Section, error) {
	b, err := c.Board(ctx, ref)
	if err != nil {
		return nil, err
	}
	source := boardPath(ref)
	data, _, err := c.resource(ctx, "BoardSectionResource", source, map[string]any{
		"board_id": b.ID,
	})
	if err != nil {
		if err == ErrNotFound {
			return nil, nil
		}
		return nil, err
	}
	var raws []rawSection
	if err := json.Unmarshal(data, &raws); err != nil {
		return nil, err
	}
	out := make([]*Section, 0, len(raws))
	for i := range raws {
		if s := sectionFromRaw(&raws[i], b.ID); s != nil {
			out = append(out, s)
		}
	}
	return out, nil
}

// pickBoard chooses the board in the bootstrap state whose URL matches the
// requested path. When only one board is present it is returned regardless, so a
// path with a stray trailing form still resolves. Secret boards are skipped.
func pickBoard(st *reduxState, path string) *Board {
	want := strings.Trim(path, "/")
	var only *rawBoard
	count := 0
	for id := range st.Boards {
		r := st.Boards[id]
		if r.Privacy == "secret" {
			continue
		}
		count++
		rb := r
		only = &rb
		if strings.Trim(r.URL, "/") == want {
			return boardFromRaw(&rb)
		}
	}
	if count == 1 {
		return boardFromRaw(only)
	}
	return nil
}

// boardPath normalises a board reference to a leading-and-trailing-slashed path
// ("/user/slug/"). A full URL is reduced to its path; a bare "user/slug" is
// wrapped.
func boardPath(ref string) string {
	ref = strings.TrimSpace(ref)
	if i := strings.Index(ref, "://"); i >= 0 {
		rest := ref[i+3:]
		if s := strings.IndexByte(rest, '/'); s >= 0 {
			ref = rest[s:]
		}
	}
	ref = strings.Trim(ref, "/")
	return "/" + ref + "/"
}
