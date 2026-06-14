// Package pinterest is the library behind the pin command line: the HTTP
// client, the Pinterest resource API, the page bootstrap parser, and the typed
// records every command emits.
//
// Pinterest serves its public data two ways. Board and user pages embed a JSON
// blob (__PWS_DATA__) that carries the entity and its first grid of pins, parsed
// in bootstrap.go. Everything that paginates (search, related pins, a board's
// feed, a topic's feed) is read from the resource API: GET
// /resource/<Name>Resource/get/ with the request encoded in a `data` query
// parameter, handled in resource.go. Both work for a logged-out reader. The
// client warms up a csrftoken from the public homepage, the handshake a browser
// makes before its first XHR, not a login.
package pinterest

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"sync"
	"time"
)

// Client talks to Pinterest over HTTP. It holds a cookie jar so the csrftoken
// obtained at warmup rides along on every resource call, paces requests, retries
// the transient failures, and caches response bodies on disk.
type Client struct {
	HTTP      *http.Client
	UserAgent string
	Delay     time.Duration
	Retries   int

	cache   *cache
	refresh bool

	mu     sync.Mutex
	last   time.Time
	csrf   string
	warmed bool
}

// NewClient builds a client from cfg. The cookie jar is required: the warmup
// request deposits the csrftoken cookie that later resource calls echo back in
// the X-CSRFToken header.
func NewClient(cfg Config) *Client {
	jar, _ := cookiejar.New(nil)
	c := &Client{
		HTTP:      &http.Client{Timeout: cfg.Timeout, Jar: jar},
		UserAgent: cfg.UserAgent,
		Delay:     cfg.Delay,
		Retries:   cfg.Retries,
		refresh:   cfg.Refresh,
	}
	if c.UserAgent == "" {
		c.UserAgent = DefaultUserAgent
	}
	// --refresh keeps the cache (so it is rewritten) but skips reads. --no-cache
	// drops it entirely.
	if !cfg.NoCache {
		c.cache = newCache(cfg.CacheDir, cfg.CacheTTL)
	}
	return c
}

// warmup makes the one homepage request that seeds the cookie jar with a
// csrftoken. It runs at most once per client. A warmup failure is reported, so a
// blanket block surfaces on the first call rather than as a confusing decode
// error later.
func (c *Client) warmup(ctx context.Context) error {
	c.mu.Lock()
	done := c.warmed
	c.mu.Unlock()
	if done {
		return nil
	}
	if _, err := c.fetch(ctx, BaseURL+"/", false, ""); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.warmed = true
	if u, err := url.Parse(BaseURL + "/"); err == nil {
		for _, ck := range c.HTTP.Jar.Cookies(u) {
			if ck.Name == "csrftoken" {
				c.csrf = ck.Value
			}
		}
	}
	return nil
}

// fetch performs one paced, retried, cached GET. json selects the Accept and the
// XHR headers a resource call needs; referer is set on resource calls so the
// request looks like it came from the page it reads.
func (c *Client) fetch(ctx context.Context, rawURL string, json bool, referer string) ([]byte, error) {
	if !c.refresh {
		if b, ok := c.cache.get(rawURL); ok {
			return b, nil
		}
	}
	var lastErr error
	for attempt := 0; attempt <= c.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, rawURL, json, referer)
		if err == nil {
			c.cache.put(rawURL, body)
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, lastErr
}

func (c *Client) do(ctx context.Context, rawURL string, json bool, referer string) (body []byte, retry bool, err error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.UserAgent)
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	if json {
		req.Header.Set("Accept", "application/json, text/javascript, */*, q=0.01")
		req.Header.Set("X-Requested-With", "XMLHttpRequest")
		req.Header.Set("X-Pinterest-PWS-Handler", "www/[username].js")
		if c.csrf != "" {
			req.Header.Set("X-CSRFToken", c.csrf)
		}
		if referer != "" {
			req.Header.Set("Referer", referer)
		}
	} else {
		req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	}

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	switch {
	case resp.StatusCode == http.StatusOK:
		// fall through to read the body
	case resp.StatusCode == http.StatusTooManyRequests:
		return nil, true, ErrRateLimited
	case resp.StatusCode >= 500:
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	case resp.StatusCode == http.StatusForbidden:
		return nil, false, ErrBlocked
	case resp.StatusCode == http.StatusNotFound:
		return nil, false, ErrNotFound
	default:
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

// pace blocks until at least Delay has passed since the previous request.
func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.Delay <= 0 {
		c.last = time.Now()
		return
	}
	if wait := c.Delay - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}

// page fetches one HTML page after warming the session. It backs the reads that
// take their metadata from the embedded bootstrap blob (a board, a user).
func (c *Client) page(ctx context.Context, path string) ([]byte, error) {
	if err := c.warmup(ctx); err != nil {
		return nil, err
	}
	return c.fetch(ctx, BaseURL+path, false, "")
}

// ClearCache removes the on-disk cache. It backs `pin cache clear`.
func (c *Client) ClearCache() error { return c.cache.clear() }
