package pinterest

import (
	"context"
	"net/url"
	"strings"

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
// Domain also builds the standalone pin binary (see cli.NewApp), so the
// binary and a host share one source of truth.
//
// This is the scaffold's starting point: one resource type, "page", served by a
// resolver op and a list op. Add your real types here as you model the site.
func init() { kit.Register(Domain{}) }

// Domain is the pinterest driver. It carries no state; the per-run client is
// built by the factory Register hands kit.
type Domain struct{}

// Info describes the scheme, the hostnames a pasted link is matched against, and
// the identity reused for the binary's help and version.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "pinterest",
		Hosts:  []string{Host},
		Identity: kit.Identity{
			Binary: "pin",
			Short:  "Crawl public Pinterest pins, boards, and users into structured records",
			Long: `Crawl public Pinterest pins, boards, and users into structured records

pin reads public pinterest data over plain HTTPS, shapes it into
clean records, and prints output that pipes into the rest of your tools. No API
key, nothing to run alongside it.`,
			Site: Host,
			Repo: "https://github.com/tamnd/pinterest-cli",
		},
	}
}

// Register installs the client factory and every operation onto app. A resolver
// op (Single) names its own record type and answers `ant get`; a List op
// enumerates a parent resource's members and answers `ant ls`.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)

	// Resolver op: one record per id, the home of `pin page` and
	// `ant get pinterest://page/<id>`.
	kit.Handle(app, kit.OpMeta{Name: "page", Group: "read", Single: true,
		Summary: "Fetch a page by path or URL", URIType: "page", Resolver: true,
		Args: []kit.Arg{{Name: "ref", Help: "page path or URL"}}}, getPage)

	// List op: members of a page, the home of `pin links` and `ant ls`.
	// It emits page stubs, so every listed member is itself an addressable
	// pinterest://page/ URI a host can follow.
	kit.Handle(app, kit.OpMeta{Name: "links", Group: "read", List: true,
		Summary: "List the pages a page links to", URIType: "page",
		Args: []kit.Arg{{Name: "ref", Help: "page path or URL"}}}, listLinks)
}

// newClient builds the client from the host-resolved config, so a host and the
// standalone binary pace and identify themselves the same way.
func newClient(_ context.Context, cfg kit.Config) (any, error) {
	c := NewClient()
	if cfg.UserAgent != "" {
		c.UserAgent = cfg.UserAgent
	}
	if cfg.Rate > 0 {
		c.Rate = cfg.Rate
	}
	if cfg.Retries > 0 {
		c.Retries = cfg.Retries
	}
	if cfg.Timeout > 0 {
		c.HTTP.Timeout = cfg.Timeout
	}
	return c, nil
}

// --- inputs ---
//
// Each handler takes a typed input struct. kit fills the fields from the tags:
// kit:"arg" is a positional argument, kit:"flag,inherit" binds the framework's
// shared flag of the same name, and kit:"inject" receives the client newClient
// builds.

type pageRef struct {
	Ref    string  `kit:"arg" help:"page path or URL"`
	Client *Client `kit:"inject"`
}

type listRef struct {
	Ref    string  `kit:"arg" help:"page path or URL"`
	Limit  int     `kit:"flag,inherit" help:"max results"`
	Client *Client `kit:"inject"`
}

// --- handlers ---

func getPage(ctx context.Context, in pageRef, emit func(*Page) error) error {
	p, err := in.Client.GetPage(ctx, pagePath(in.Ref))
	if err != nil {
		return mapErr(err)
	}
	return emit(p)
}

func listLinks(ctx context.Context, in listRef, emit func(*Page) error) error {
	pages, err := in.Client.PageLinks(ctx, pagePath(in.Ref), in.Limit)
	if err != nil {
		return mapErr(err)
	}
	for _, p := range pages {
		if err := emit(p); err != nil {
			return err
		}
	}
	return nil
}

// --- Resolver: the URI-native string functions, pure and network-free ---

// Classify turns any accepted input — a bare path or a full pinterest.com URL —
// into the canonical (type, id), so `ant resolve` and `ant url` touch no network.
func (Domain) Classify(input string) (uriType, id string, err error) {
	id = pagePath(input)
	if id == "" {
		return "", "", errs.Usage("unrecognized pinterest reference: %q", input)
	}
	return "page", id, nil
}

// Locate is the inverse: the live https URL for a (type, id).
func (Domain) Locate(uriType, id string) (string, error) {
	if uriType != "page" {
		return "", errs.Usage("pinterest has no resource type %q", uriType)
	}
	return BaseURL + "/" + strings.Trim(id, "/"), nil
}

// --- helpers ---

// pagePath turns any accepted input into the canonical page id: the path of a
// full URL on this host, or a bare path with its slashes trimmed.
func pagePath(input string) string {
	input = strings.TrimSpace(input)
	if u, err := url.Parse(input); err == nil && (u.Scheme == "http" || u.Scheme == "https") {
		return strings.Trim(u.Path, "/")
	}
	return strings.Trim(input, "/")
}

// mapErr converts a library error into the kit error kind that carries the right
// exit code, so a host renders the same outcomes the standalone binary does. As
// you add sentinel errors to the library, map them here, for example:
//
//	case errors.Is(err, ErrNotFound):
//		return errs.NotFound("%s", err.Error())
//	case errors.Is(err, ErrRateLimited):
//		return errs.RateLimited("%s", err.Error())
func mapErr(err error) error {
	return err
}
