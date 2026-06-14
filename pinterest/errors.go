package pinterest

import "errors"

// The library reports its outcomes as a few sentinel errors. domain.go's mapErr
// translates each into the kit error kind that carries the matching exit code,
// so the standalone binary and a host agree on what a wall, a throttle, and a
// miss mean.
var (
	// ErrNotFound is a 404 or an empty resource: the pin, board, or user does
	// not exist, or is not visible to a logged-out reader. Exit code 6.
	ErrNotFound = errors.New("not found")

	// ErrRateLimited is a sustained HTTP 429 after the client's own retries.
	// Slow down with --rate. Exit code 5.
	ErrRateLimited = errors.New("rate limited")

	// ErrBlocked is a 403 or a login wall: Pinterest declined to serve the
	// surface to an anonymous reader, which datacenter and CI addresses see more
	// often than home networks do. Exit code 4.
	ErrBlocked = errors.New("blocked")
)
