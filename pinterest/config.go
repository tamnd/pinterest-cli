package pinterest

import "time"

// Host is the Pinterest hostname this client talks to and the host the URI
// driver in domain.go claims.
const Host = "www.pinterest.com"

// BaseURL is the root every request is built from.
const BaseURL = "https://" + Host

// DefaultUserAgent is sent with every request. Pinterest serves its public
// pages and its resource endpoints to a normal browser; a browser User-Agent is
// what keeps a logged-out reader unblocked. Override it with --user-agent.
const DefaultUserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) " +
	"AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36"

// Defaults for the polite client. A one second gap between requests is gentle
// enough for steady reading without tripping the rate limiter.
const (
	DefaultDelay    = time.Second
	DefaultRetries  = 3
	DefaultTimeout  = 30 * time.Second
	DefaultCacheTTL = 24 * time.Hour

	// defaultPageSize is the number of items asked for per resource page. 25 is
	// the value the web client uses for its grids.
	defaultPageSize = 25
)

// Config carries the knobs the client reads. It is built from the kit framework
// config in ClientFromConfig, so a --rate or --timeout on the command line and
// the same value resolved by a host both land here.
type Config struct {
	UserAgent string
	// Delay is the minimum gap between requests. Zero means no pacing.
	Delay   time.Duration
	Retries int
	Timeout time.Duration

	// CacheDir is where fetched pages and resource responses are cached. Empty
	// disables the cache, as does NoCache.
	CacheDir string
	CacheTTL time.Duration
	NoCache  bool
	// Refresh fetches fresh copies and rewrites the cache, ignoring any hit.
	Refresh bool
}

// DefaultConfig returns the baseline configuration: a browser User-Agent, a one
// second pace, three retries, a 30s timeout, and a one day cache.
func DefaultConfig() Config {
	return Config{
		UserAgent: DefaultUserAgent,
		Delay:     DefaultDelay,
		Retries:   DefaultRetries,
		Timeout:   DefaultTimeout,
		CacheTTL:  DefaultCacheTTL,
	}
}
