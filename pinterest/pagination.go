package pinterest

import "strings"

// A Pinterest feed is paginated with an opaque bookmark string. Each resource
// response carries the bookmark to pass back for the next page; the feed is
// exhausted when the bookmark is one of the end sentinels below.
//
// isEndBookmark recognises all three forms Pinterest uses to mean "no more":
// the empty string, the literal "-end-", and a base64 token that begins
// "Y2JOb25l" (which decodes to "none;").
func isEndBookmark(b string) bool {
	return b == "" || b == "-end-" || strings.HasPrefix(b, "Y2JOb25l")
}
