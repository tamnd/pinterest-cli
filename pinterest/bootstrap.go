package pinterest

import (
	"encoding/json"
	"errors"
	"strings"
)

// A Pinterest board or user page ships the entity it shows inside a script tag,
// as JSON assigned to __PWS_DATA__ (older pages used __PWS_INITIAL_PROPS__). The
// blob holds an initialReduxState with boards, users, and pins keyed by id, plus
// the first grid of pins. Reading metadata from the page avoids a second
// resource round trip and gives the ids the feed resources need.

var bootstrapMarkers = []string{"__PWS_DATA__", "__PWS_INITIAL_PROPS__"}

// errNoBootstrap means no embedded JSON blob was found in the HTML.
var errNoBootstrap = errors.New("no bootstrap data in page")

// reduxState is the slice of the bootstrap blob this library reads. Pinterest
// nests it under props for __PWS_DATA__ and at the top level for the older
// marker, so both shapes are decoded and merged.
type reduxState struct {
	Boards map[string]rawBoard `json:"boards"`
	Users  map[string]rawUser  `json:"users"`
	Pins   map[string]rawPin   `json:"pins"`
}

type bootstrapBlob struct {
	Props struct {
		InitialReduxState reduxState `json:"initialReduxState"`
	} `json:"props"`
	InitialReduxState reduxState `json:"initialReduxState"`
}

// extractBootstrap pulls the first bootstrap JSON object out of page HTML, trying
// each marker in turn. Pinterest carries the markers as script-tag ids
// (id="__PWS_DATA__"), so the object is the first brace-balanced span after the
// marker. It exists mainly for tests; bootstrap reads every marker.
func extractBootstrap(html []byte) (json.RawMessage, error) {
	s := string(html)
	for _, marker := range bootstrapMarkers {
		if raw, ok := extractMarker(s, marker); ok {
			return raw, nil
		}
	}
	return nil, errNoBootstrap
}

// extractMarker reads the brace-balanced JSON object that follows one marker in
// s, ignoring braces inside strings. It reports false when the marker is absent
// or the braces never balance.
func extractMarker(s, marker string) (json.RawMessage, bool) {
	i := strings.Index(s, marker)
	if i < 0 {
		return nil, false
	}
	start := strings.IndexByte(s[i:], '{')
	if start < 0 {
		return nil, false
	}
	start += i
	if end := matchBrace(s, start); end > start {
		return json.RawMessage(s[start:end]), true
	}
	return nil, false
}

// matchBrace returns the index just past the '}' that closes the '{' at start,
// or -1 if the braces never balance. Braces inside double-quoted strings are
// skipped, and a backslash escapes the next character.
func matchBrace(s string, start int) int {
	depth := 0
	inStr := false
	esc := false
	for i := start; i < len(s); i++ {
		ch := s[i]
		if inStr {
			switch {
			case esc:
				esc = false
			case ch == '\\':
				esc = true
			case ch == '"':
				inStr = false
			}
			continue
		}
		switch ch {
		case '"':
			inStr = true
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i + 1
			}
		}
	}
	return -1
}

// bootstrap parses page HTML and returns the merged redux state. It reads every
// marker, because the entity maps are split across them: recent pages keep
// initialReduxState in __PWS_INITIAL_PROPS__ while __PWS_DATA__ carries routing
// and resource responses. Each marker's state is folded in, and within a marker
// the props nesting wins over the top level. An entity present in any marker is
// kept.
func bootstrap(html []byte) (*reduxState, error) {
	s := string(html)
	st := &reduxState{
		Boards: map[string]rawBoard{},
		Users:  map[string]rawUser{},
		Pins:   map[string]rawPin{},
	}
	found := false
	for _, marker := range bootstrapMarkers {
		raw, ok := extractMarker(s, marker)
		if !ok {
			continue
		}
		var blob bootstrapBlob
		if err := json.Unmarshal(raw, &blob); err != nil {
			continue
		}
		found = true
		mergeMap(st.Boards, blob.Props.InitialReduxState.Boards, blob.InitialReduxState.Boards)
		mergeMap(st.Users, blob.Props.InitialReduxState.Users, blob.InitialReduxState.Users)
		mergeMap(st.Pins, blob.Props.InitialReduxState.Pins, blob.InitialReduxState.Pins)
	}
	if !found {
		return nil, errNoBootstrap
	}
	return st, nil
}

// mergeMap copies entries from the source maps into dst without overwriting an
// entry already present, so the first marker that carries an id wins.
func mergeMap[T any](dst map[string]T, sources ...map[string]T) {
	for _, src := range sources {
		for k, v := range src {
			if _, ok := dst[k]; !ok {
				dst[k] = v
			}
		}
	}
}
