package pinterest

import (
	"errors"
	"testing"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

// These tests are offline: they exercise the domain wiring, the pure reference
// functions, and the host round trip, none of which need the network.

func TestDomainInfo(t *testing.T) {
	info := Domain{}.Info()
	if info.Scheme != "pinterest" {
		t.Errorf("Scheme = %q, want pinterest", info.Scheme)
	}
	if len(info.Hosts) == 0 || info.Hosts[0] != Host {
		t.Errorf("Hosts = %v, want first %s", info.Hosts, Host)
	}
	if info.Identity.Binary != "pin" {
		t.Errorf("Identity.Binary = %q, want pin", info.Identity.Binary)
	}
}

func TestDomainRegistersOps(t *testing.T) {
	app := kit.New(Identity())
	Domain{}.Register(app)
	have := map[string]bool{}
	for _, op := range app.Ops() {
		m := op.Meta()
		path := m.Name
		if m.Parent != "" {
			path = m.Parent + " " + m.Name
		}
		have[path] = true
	}
	for _, w := range []string{
		"get", "search", "related", "topic", "trending",
		"board show", "board pins", "board sections",
		"user show", "user pins", "user boards",
		"ref id", "ref url",
	} {
		if !have[w] {
			t.Errorf("missing operation %q", w)
		}
	}
}

func TestClassify(t *testing.T) {
	cases := []struct{ in, kind, id string }{
		{"123456", "pin", "123456"},
		{"https://www.pinterest.com/pin/789/", "pin", "789"},
		{"@alice", "user", "alice"},
		{"alice", "user", "alice"},
		{"alice/garden-ideas", "board", "alice/garden-ideas"},
		{"alice/_saved", "user", "alice"},
		{"https://www.pinterest.com/ideas/home-decor/912901846274/", "topic", "home-decor"},
	}
	for _, tc := range cases {
		r := Classify(tc.in)
		if r.Kind != tc.kind || r.ID != tc.id {
			t.Errorf("Classify(%q) = (%q, %q), want (%q, %q)", tc.in, r.Kind, r.ID, tc.kind, tc.id)
		}
	}
}

func TestURLFor(t *testing.T) {
	cases := map[string]string{
		"pin/789":    BaseURL + "/pin/789/",
		"user/alice": BaseURL + "/alice/",
		"board/a/b":  BaseURL + "/a/b/",
		"topic/home": BaseURL + "/ideas/home/",
	}
	for kindID, want := range cases {
		parts := splitSegs(kindID)
		got := URLFor(parts[0], joinFrom(parts, 1))
		if got != want {
			t.Errorf("URLFor(%q) = %q, want %q", kindID, got, want)
		}
	}
}

func TestDomainClassifyUnknown(t *testing.T) {
	if _, _, err := (Domain{}).Classify(""); err == nil {
		t.Error("empty input should be a usage error")
	}
}

func TestClientFromConfig(t *testing.T) {
	def := DefaultConfig()
	c := ClientFromConfig(kit.Config{
		Rate: 0, Retries: -1, Timeout: 0,
		Extra: map[string]string{"user-agent": "x/1"},
	})
	if c.Delay != def.Delay {
		t.Errorf("delay = %v, want default %v", c.Delay, def.Delay)
	}
	if c.UserAgent != "x/1" {
		t.Errorf("user-agent = %q, want x/1", c.UserAgent)
	}
}

func TestDefaults(t *testing.T) {
	var c kit.Config
	Defaults(&c)
	def := DefaultConfig()
	if c.Rate != def.Delay || c.Timeout != def.Timeout || c.UserAgent != def.UserAgent {
		t.Errorf("Defaults did not seed pinterest baseline: %+v", c)
	}
}

func TestMapErr(t *testing.T) {
	if mapErr(nil) != nil {
		t.Error("nil should map to nil")
	}
	if got := mapErr(ErrNotFound); errs.KindOf(got) != errs.KindNotFound {
		t.Errorf("ErrNotFound maps to %v, want not-found", errs.KindOf(got))
	}
	if got := mapErr(ErrRateLimited); errs.KindOf(got) != errs.KindRateLimited {
		t.Errorf("ErrRateLimited maps to %v, want rate-limited", errs.KindOf(got))
	}
	if got := mapErr(ErrBlocked); errs.KindOf(got) != errs.KindNeedAuth {
		t.Errorf("ErrBlocked maps to %v, want need-auth", errs.KindOf(got))
	}
	boom := errors.New("boom")
	if got := mapErr(boom); !errors.Is(got, boom) {
		t.Errorf("other error not passed through: %v", got)
	}
}

func TestLimitOr(t *testing.T) {
	if got := limitOr(0, 25); got != 25 {
		t.Errorf("limitOr(0,25) = %d, want 25", got)
	}
	if got := limitOr(5, 25); got != 5 {
		t.Errorf("limitOr(5,25) = %d, want 5", got)
	}
}

// TestHostWiring mounts the driver in a kit Host and checks the round trip: a
// Pin mints to its URI, and a bare id resolves back to the same URI.
func TestHostWiring(t *testing.T) {
	h, err := kit.Open()
	if err != nil {
		t.Fatal(err)
	}
	p := &Pin{ID: "789", URL: BaseURL + "/pin/789/"}
	u, err := h.Mint(p)
	if err != nil {
		t.Fatalf("Mint: %v", err)
	}
	if want := "pinterest://pin/789"; u.String() != want {
		t.Errorf("Mint = %q, want %q", u.String(), want)
	}
	got, err := h.ResolveOn("pinterest", "456")
	if err != nil || got.String() != "pinterest://pin/456" {
		t.Errorf("ResolveOn = (%q, %v), want pinterest://pin/456", got.String(), err)
	}
}

// joinFrom rebuilds an id from path segments at or after index i.
func joinFrom(parts []string, i int) string {
	out := ""
	for ; i < len(parts); i++ {
		if out != "" {
			out += "/"
		}
		out += parts[i]
	}
	return out
}
