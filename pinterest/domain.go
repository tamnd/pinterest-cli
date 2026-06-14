package pinterest

import (
	"context"
	"errors"
	"time"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

// domain.go exposes pinterest as a kit Domain: a driver that a multi-domain
// host (ant) enables with a single blank import,
//
//	import _ "github.com/tamnd/pinterest-cli/pinterest"
//
// exactly as a database/sql program enables a driver with `import _
// "github.com/lib/pq"`. The init below registers it; the host then dereferences
// pinterest:// URIs by routing to the operations Register installs. The same
// Domain also builds the standalone pin binary (see cli.NewApp), so the binary
// and a host share one source of truth.
func init() { kit.Register(Domain{}) }

// Domain is the pinterest driver. It carries no state; the per-run client is
// built by the factory Register hands kit.
type Domain struct{}

// Info describes the scheme, the hostnames a pasted link is matched against, and
// the identity reused for the binary's help and version.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme:   "pinterest",
		Aliases:  []string{"pin"},
		Hosts:    []string{Host, "pinterest.com"},
		Identity: Identity(),
	}
}

// Identity is the fixed description of the pinterest CLI, shared by the domain
// and the standalone composition root so help and version read the same
// everywhere.
func Identity() kit.Identity {
	return kit.Identity{
		Binary: "pin",
		Short:  "Crawl public Pinterest pins, boards, and users into structured records",
		Long: `pin reads public Pinterest data the way a logged-out browser does:
a pin and its related feed, a search, a board and its pins and
sections, a user and their saved pins and boards, a topic feed, and
the trending interests. No API key, no login, nothing to run
alongside it. It returns records as a table, JSON, JSONL, CSV, TSV,
or URLs, and serves the same operations over HTTP and MCP.

pin is an independent tool and is not affiliated with Pinterest.`,
		Site: BaseURL,
		Repo: "https://github.com/tamnd/pinterest-cli",
	}
}

// Register installs the client factory and every operation onto app. A resolver
// op (Single) names its own record type and answers `ant get`; a List op
// enumerates a parent resource's members and answers `ant ls`.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)
	app.CommandGroup("read", "Read public Pinterest data")
	app.CommandGroup("board", "Read a board, its pins, and its sections")
	app.CommandGroup("user", "Read a profile, its saved pins, and its boards")
	app.CommandGroup("ref", "Resolve references to ids and URLs (offline)")

	// Pins.
	kit.Handle(app, kit.OpMeta{
		Name: "get", Group: "read", Single: true,
		Summary: "Show one pin by id or URL",
		URIType: "pin", Resolver: true,
		Args: []kit.Arg{{Name: "ref", Help: "pin id or pinterest.com/pin URL"}},
	}, getPin)

	kit.Handle(app, kit.OpMeta{
		Name: "search", Group: "read",
		Summary: "Search Pinterest for pins",
		URIType: "pin",
		Args:    []kit.Arg{{Name: "query", Help: "search query"}},
	}, search)

	kit.Handle(app, kit.OpMeta{
		Name: "related", Group: "read",
		Summary: "Pins related to a given pin",
		URIType: "pin",
		Args:    []kit.Arg{{Name: "ref", Help: "pin id or pinterest.com/pin URL"}},
	}, related)

	kit.Handle(app, kit.OpMeta{
		Name: "topic", Group: "read",
		Summary: "Pins under a topic (interest) slug",
		URIType: "pin",
		Args:    []kit.Arg{{Name: "slug", Help: "interest slug, e.g. home-decor"}},
	}, topic)

	kit.Handle(app, kit.OpMeta{
		Name: "trending", Group: "read",
		Summary: "The trending interest topics",
		URIType: "topic",
	}, trending)

	// Board: metadata, its pins, its sections.
	kit.Handle(app, kit.OpMeta{
		Name: "show", Parent: "board", Single: true,
		Summary: "Show one board's metadata",
		URIType: "board", Resolver: true,
		Args: []kit.Arg{{Name: "ref", Help: "board URL or user/slug path"}},
	}, getBoard)

	kit.Handle(app, kit.OpMeta{
		Name: "pins", Parent: "board",
		Summary: "List a board's pins",
		URIType: "pin",
		Args:    []kit.Arg{{Name: "ref", Help: "board URL or user/slug path"}},
	}, boardPins)

	kit.Handle(app, kit.OpMeta{
		Name: "sections", Parent: "board",
		Summary: "List a board's sections",
		URIType: "section",
		Args:    []kit.Arg{{Name: "ref", Help: "board URL or user/slug path"}},
	}, boardSections)

	// User: metadata, saved pins, boards.
	kit.Handle(app, kit.OpMeta{
		Name: "show", Parent: "user", Single: true,
		Summary: "Show one profile's metadata",
		URIType: "user", Resolver: true,
		Args: []kit.Arg{{Name: "name", Help: "username, @handle, or profile URL"}},
	}, getUser)

	kit.Handle(app, kit.OpMeta{
		Name: "pins", Parent: "user",
		Summary: "List a user's saved pins",
		URIType: "pin",
		Args:    []kit.Arg{{Name: "name", Help: "username, @handle, or profile URL"}},
	}, userPins)

	kit.Handle(app, kit.OpMeta{
		Name: "boards", Parent: "user",
		Summary: "List a user's public boards",
		URIType: "board",
		Args:    []kit.Arg{{Name: "name", Help: "username, @handle, or profile URL"}},
	}, userBoards)

	// Reference tools (offline).
	kit.Handle(app, kit.OpMeta{
		Name: "id", Parent: "ref", Single: true,
		Summary: "Classify a reference into its (kind, id)",
		Args:    []kit.Arg{{Name: "ref", Help: "any Pinterest URL, path, handle, or id"}},
	}, classifyRef)

	kit.Handle(app, kit.OpMeta{
		Name: "url", Parent: "ref", Single: true,
		Summary: "Build the canonical URL for a (kind, id)",
		Args: []kit.Arg{
			{Name: "kind", Help: "pin, board, user, or topic"},
			{Name: "id", Help: "the id or slug for that kind"},
		},
	}, buildURL)
}

// newClient builds the client from the host-resolved config, so a host and the
// standalone binary pace and identify themselves the same way.
func newClient(_ context.Context, cfg kit.Config) (any, error) {
	return ClientFromConfig(cfg), nil
}

// ClientFromConfig maps the framework config onto a pinterest.Config and returns
// a client.
func ClientFromConfig(cfg kit.Config) *Client {
	pc := DefaultConfig()
	if cfg.Rate > 0 {
		pc.Delay = cfg.Rate
	}
	if cfg.Retries >= 0 {
		pc.Retries = cfg.Retries
	}
	if cfg.Timeout > 0 {
		pc.Timeout = cfg.Timeout
	}
	if ua := cfg.Extra["user-agent"]; ua != "" {
		pc.UserAgent = ua
	} else if cfg.UserAgent != "" {
		pc.UserAgent = cfg.UserAgent
	}
	pc.CacheDir = cfg.CacheDir
	pc.NoCache = cfg.NoCache
	if ttl := cfg.Extra["cache-ttl"]; ttl != "" {
		if d, err := time.ParseDuration(ttl); err == nil {
			pc.CacheTTL = d
		}
	}
	pc.Refresh = cfg.Extra["refresh"] == "true"
	return NewClient(pc)
}

// Defaults seeds the framework baseline with pinterest's own values, so an unset
// --rate or --timeout uses the pinterest default rather than the generic kit
// one. It is passed to kit.New via kit.WithDefaults.
func Defaults(c *kit.Config) {
	def := DefaultConfig()
	c.Rate = def.Delay
	c.Retries = def.Retries
	c.Timeout = def.Timeout
	c.UserAgent = def.UserAgent
}

// Classify turns any accepted input into the canonical (type, id), so `ant
// resolve` and `ant url` touch no network.
func (Domain) Classify(input string) (uriType, id string, err error) {
	r := Classify(input)
	if r.Kind == "unknown" {
		return "", "", errs.Usage("unrecognized pinterest reference: %q", input)
	}
	return r.Kind, r.ID, nil
}

// Locate is the inverse: the live https URL for a (type, id).
func (Domain) Locate(uriType, id string) (string, error) {
	u := URLFor(uriType, id)
	if u == "" {
		return "", errs.Usage("pinterest has no resource type %q", uriType)
	}
	return u, nil
}

// mapErr translates a library error into a kit error so the exit code matches
// the rest of the fleet: a missing entity reads as "not found" (exit 6), a
// throttle as "rate limited" (exit 5), and a login wall as "need auth" (exit 4).
func mapErr(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, ErrNotFound):
		return errs.NotFound("%s", err.Error())
	case errors.Is(err, ErrRateLimited):
		return errs.RateLimited("%s", err.Error())
	case errors.Is(err, ErrBlocked):
		return errs.NeedAuth("%s", err.Error())
	default:
		return err
	}
}

// limitOr returns the operator's --limit when set, else the command's own
// default fetch count.
func limitOr(limit, def int) int {
	if limit > 0 {
		return limit
	}
	return def
}
