package pinterest

import (
	"strings"
)

// ids.go resolves a reference to a (kind, id) pair and builds canonical URLs,
// all offline. It backs `pin id` and `pin url`, and the Resolver the ant host
// calls to turn a pinterest:// URI into the right command.

// Classify reads a reference (a URL, a path, a handle, or a bare id) and reports
// what it points at. Kind is one of pin, board, user, topic, or unknown.
func Classify(ref string) Ref {
	in := strings.TrimSpace(ref)
	r := Ref{Input: in, Kind: "unknown"}
	if in == "" {
		return r
	}

	// A bare @handle is always a user.
	if strings.HasPrefix(in, "@") {
		r.Kind, r.ID = "user", userName(in)
		r.URL = URLFor(r.Kind, r.ID)
		return r
	}

	path := refPath(in)
	segs := splitSegs(path)

	switch {
	case len(segs) == 0:
		return r
	case segs[0] == "pin" && len(segs) >= 2:
		r.Kind, r.ID = "pin", segs[1]
	case segs[0] == "ideas" && len(segs) >= 3:
		// /ideas/<slug>/<id>/ -> the slug is what the topic feed needs.
		r.Kind, r.ID = "topic", segs[1]
	case segs[0] == "ideas" && len(segs) == 2:
		r.Kind, r.ID = "topic", segs[1]
	case len(segs) == 1:
		// A single segment that is all digits is a pin id; otherwise a handle.
		if isDigits(segs[0]) {
			r.Kind, r.ID = "pin", segs[0]
		} else {
			r.Kind, r.ID = "user", segs[0]
		}
	case len(segs) >= 2:
		// Reserved profile sub-pages (/user/boards, /user/_saved) are the user.
		if reservedUserPage(segs[1]) {
			r.Kind, r.ID = "user", segs[0]
		} else {
			r.Kind, r.ID = "board", segs[0]+"/"+segs[1]
		}
	}
	r.URL = URLFor(r.Kind, r.ID)
	return r
}

// URLFor builds the canonical Pinterest URL for a (kind, id) pair.
func URLFor(kind, id string) string {
	switch kind {
	case "pin":
		return BaseURL + "/pin/" + id + "/"
	case "board":
		return BaseURL + "/" + strings.Trim(id, "/") + "/"
	case "user":
		return BaseURL + "/" + id + "/"
	case "topic":
		return BaseURL + "/ideas/" + id + "/"
	default:
		return ""
	}
}

// refPath reduces a reference to a site path: a full URL loses scheme and host,
// a bare handle or path is returned trimmed.
func refPath(ref string) string {
	ref = strings.TrimPrefix(ref, "@")
	if i := strings.Index(ref, "://"); i >= 0 {
		rest := ref[i+3:]
		if s := strings.IndexByte(rest, '/'); s >= 0 {
			return rest[s:]
		}
		return "/"
	}
	if !strings.HasPrefix(ref, "/") {
		ref = "/" + ref
	}
	return ref
}

func splitSegs(path string) []string {
	var out []string
	for _, s := range strings.Split(path, "/") {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// reservedUserPage reports whether a second path segment is a profile sub-page
// rather than a board slug.
func reservedUserPage(seg string) bool {
	switch seg {
	case "_saved", "_created", "boards", "pins", "followers", "following", "_tools":
		return true
	}
	return false
}
