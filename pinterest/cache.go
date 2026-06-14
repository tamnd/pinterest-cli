package pinterest

import (
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

// cache is a small on-disk store of fetched responses, keyed by request URL.
// Pinterest pages and resource responses are large, so caching them keeps
// repeated reads off the network and keeps a development session polite. The
// cache is content only: a hit is served when the file is younger than ttl.
type cache struct {
	dir string
	ttl time.Duration
}

// newCache returns a cache rooted at dir, or nil when caching is disabled (an
// empty dir or a non-positive ttl). A nil cache is safe to call: get misses and
// put is a no-op.
func newCache(dir string, ttl time.Duration) *cache {
	if dir == "" || ttl <= 0 {
		return nil
	}
	return &cache{dir: dir, ttl: ttl}
}

// key turns a request URL into a stable filename. The resource API appends a
// per-request cache buster (`_=<millis>`); stripping it keeps the same logical
// request mapping to one cache entry across runs.
func cacheKey(rawURL string) string {
	if u, err := url.Parse(rawURL); err == nil {
		q := u.Query()
		q.Del("_")
		u.RawQuery = q.Encode()
		rawURL = u.String()
	}
	sum := sha256.Sum256([]byte(rawURL))
	return hex.EncodeToString(sum[:])
}

func (c *cache) path(rawURL string) string {
	return filepath.Join(c.dir, cacheKey(rawURL)+".cache")
}

// get returns the cached body for rawURL when it exists and is fresh.
func (c *cache) get(rawURL string) ([]byte, bool) {
	if c == nil {
		return nil, false
	}
	p := c.path(rawURL)
	fi, err := os.Stat(p)
	if err != nil {
		return nil, false
	}
	if time.Since(fi.ModTime()) > c.ttl {
		return nil, false
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, false
	}
	return b, true
}

// put writes body to the cache for rawURL, creating the directory on first use.
// A write failure is not fatal: the body is already in hand.
func (c *cache) put(rawURL string, body []byte) {
	if c == nil {
		return
	}
	if err := os.MkdirAll(c.dir, 0o755); err != nil {
		return
	}
	_ = os.WriteFile(c.path(rawURL), body, 0o644)
}

// clear removes the whole cache directory.
func (c *cache) clear() error {
	if c == nil {
		return nil
	}
	return os.RemoveAll(c.dir)
}
