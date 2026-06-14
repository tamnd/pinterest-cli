package pinterest

import (
	"context"

	"github.com/tamnd/any-cli/kit/errs"
)

// ops.go holds the handler for every operation declared in domain.go. kit
// reflects each input struct into CLI flags, HTTP query params, and MCP tool
// arguments: kit:"arg" is a positional, kit:"flag,inherit" binds the shared
// --limit, and kit:"inject" receives the client newClient builds. The reference
// ops (id, url) take no client; they run offline.

// --- pins ---

type pinRef struct {
	Ref    string  `kit:"arg" help:"pin id or pinterest.com/pin URL"`
	Client *Client `kit:"inject"`
}

func getPin(ctx context.Context, in pinRef, emit func(*Pin) error) error {
	p, err := in.Client.GetPin(ctx, pinID(in.Ref))
	if err != nil {
		return mapErr(err)
	}
	return emit(p)
}

type searchIn struct {
	Query  string  `kit:"arg" help:"search query"`
	Limit  int     `kit:"flag,inherit"`
	Client *Client `kit:"inject"`
}

func search(ctx context.Context, in searchIn, emit func(*Pin) error) error {
	pins, err := in.Client.Search(ctx, in.Query, limitOr(in.Limit, 25))
	if err != nil {
		return mapErr(err)
	}
	return emitPins(pins, emit)
}

type relatedIn struct {
	Ref    string  `kit:"arg" help:"pin id or pinterest.com/pin URL"`
	Limit  int     `kit:"flag,inherit"`
	Client *Client `kit:"inject"`
}

func related(ctx context.Context, in relatedIn, emit func(*Pin) error) error {
	pins, err := in.Client.Related(ctx, pinID(in.Ref), limitOr(in.Limit, 25))
	if err != nil {
		return mapErr(err)
	}
	return emitPins(pins, emit)
}

type topicIn struct {
	Slug   string  `kit:"arg" help:"interest slug, e.g. home-decor"`
	Limit  int     `kit:"flag,inherit"`
	Client *Client `kit:"inject"`
}

func topic(ctx context.Context, in topicIn, emit func(*Pin) error) error {
	pins, err := in.Client.TopicFeed(ctx, in.Slug, limitOr(in.Limit, 25))
	if err != nil {
		return mapErr(err)
	}
	return emitPins(pins, emit)
}

type trendingIn struct {
	Limit  int     `kit:"flag,inherit"`
	Client *Client `kit:"inject"`
}

func trending(ctx context.Context, in trendingIn, emit func(*Topic) error) error {
	topics, err := in.Client.Trending(ctx, limitOr(in.Limit, 0))
	if err != nil {
		return mapErr(err)
	}
	for _, t := range topics {
		if err := emit(t); err != nil {
			return err
		}
	}
	return nil
}

// --- board ---

type boardRef struct {
	Ref    string  `kit:"arg" help:"board URL or user/slug path"`
	Client *Client `kit:"inject"`
}

func getBoard(ctx context.Context, in boardRef, emit func(*Board) error) error {
	b, err := in.Client.Board(ctx, in.Ref)
	if err != nil {
		return mapErr(err)
	}
	return emit(b)
}

type boardListIn struct {
	Ref    string  `kit:"arg" help:"board URL or user/slug path"`
	Limit  int     `kit:"flag,inherit"`
	Client *Client `kit:"inject"`
}

func boardPins(ctx context.Context, in boardListIn, emit func(*Pin) error) error {
	pins, err := in.Client.BoardPins(ctx, in.Ref, limitOr(in.Limit, 0))
	if err != nil {
		return mapErr(err)
	}
	return emitPins(pins, emit)
}

func boardSections(ctx context.Context, in boardListIn, emit func(*Section) error) error {
	sections, err := in.Client.BoardSections(ctx, in.Ref)
	if err != nil {
		return mapErr(err)
	}
	for _, s := range sections {
		if err := emit(s); err != nil {
			return err
		}
	}
	return nil
}

// --- user ---

type userListIn struct {
	Name   string  `kit:"arg" help:"username, @handle, or profile URL"`
	Limit  int     `kit:"flag,inherit"`
	Client *Client `kit:"inject"`
}

type userRef struct {
	Name   string  `kit:"arg" help:"username, @handle, or profile URL"`
	Client *Client `kit:"inject"`
}

func getUser(ctx context.Context, in userRef, emit func(*User) error) error {
	u, err := in.Client.User(ctx, in.Name)
	if err != nil {
		return mapErr(err)
	}
	return emit(u)
}

func userPins(ctx context.Context, in userListIn, emit func(*Pin) error) error {
	pins, err := in.Client.UserPins(ctx, in.Name, limitOr(in.Limit, 0))
	if err != nil {
		return mapErr(err)
	}
	return emitPins(pins, emit)
}

func userBoards(ctx context.Context, in userListIn, emit func(*Board) error) error {
	boards, err := in.Client.UserBoards(ctx, in.Name, limitOr(in.Limit, 0))
	if err != nil {
		return mapErr(err)
	}
	for _, b := range boards {
		if err := emit(b); err != nil {
			return err
		}
	}
	return nil
}

// --- reference tools (offline) ---

type refIn struct {
	Ref string `kit:"arg" help:"any Pinterest URL, path, handle, or id"`
}

func classifyRef(_ context.Context, in refIn, emit func(*Ref) error) error {
	r := Classify(in.Ref)
	if r.Kind == "unknown" {
		return errs.Usage("unrecognized pinterest reference: %q", in.Ref)
	}
	return emit(&r)
}

type urlIn struct {
	Kind string `kit:"arg" help:"pin, board, user, or topic"`
	ID   string `kit:"arg" help:"the id or slug for that kind"`
}

func buildURL(_ context.Context, in urlIn, emit func(*Ref) error) error {
	u := URLFor(in.Kind, in.ID)
	if u == "" {
		return errs.Usage("pinterest has no resource type %q", in.Kind)
	}
	return emit(&Ref{Input: in.Kind + "/" + in.ID, Kind: in.Kind, ID: in.ID, URL: u})
}

// emitPins is the small repeated loop the pin-feed handlers share.
func emitPins(pins []*Pin, emit func(*Pin) error) error {
	for _, p := range pins {
		if err := emit(p); err != nil {
			return err
		}
	}
	return nil
}

// pinID reduces a pin reference (a bare id or a /pin/<id>/ URL) to its id, so
// `pin get` and `pin related` accept either form.
func pinID(ref string) string {
	r := Classify(ref)
	if r.Kind == "pin" {
		return r.ID
	}
	return ref
}
