package pinterest

import (
	"sort"
	"strings"
	"time"
)

// parse.go maps the wire structs onto the exported records. It is where the
// quirks live: a pin's title comes from one of two fields, its image from the
// best of a handful of sizes, a video from the highest bitrate variant, and a
// created timestamp from Pinterest's RFC1123-ish format normalised to RFC3339.

// pinFromRaw converts one wire pin into a record, or nil when the input has no
// id (Pinterest sometimes pads feeds with story or ad placeholders).
func pinFromRaw(r *rawPin) *Pin {
	if r == nil || r.ID == "" {
		return nil
	}
	img := bestImage(r.Images)
	p := &Pin{
		ID:            r.ID,
		Type:          r.Type,
		Title:         pinTitle(r),
		Description:   strings.TrimSpace(r.Description),
		Link:          r.Link,
		URL:           BaseURL + "/pin/" + r.ID + "/",
		Image:         img.URL,
		ImageWidth:    img.Width,
		ImageHeight:   img.Height,
		DominantColor: r.DominantColor,
		AltText:       strings.TrimSpace(r.AutoAltText),
		Saves:         pinSaves(r),
		Comments:      r.CommentCount,
		Created:       parseTime(r.CreatedAt),
	}
	if r.Pinner != nil {
		p.Pinner = r.Pinner.Username
	}
	if r.Board != nil {
		p.Board = r.Board.Name
	}
	if v := videoURL(r.Videos); v != "" {
		p.IsVideo = true
		p.Video = v
	} else if r.IsVideo || r.Type == "video" || r.StoryPinCount > 0 {
		p.IsVideo = true
	}
	return p
}

// pinTitle prefers grid_title, the caption shown under a pin in a grid, and
// falls back to the longer title field.
func pinTitle(r *rawPin) string {
	if t := strings.TrimSpace(r.GridTitle); t != "" {
		return t
	}
	return strings.TrimSpace(r.Title)
}

// pinSaves takes the larger of the two counts Pinterest reports: repin_count on
// the pin and the saves in aggregated_pin_data, which can differ.
func pinSaves(r *rawPin) int64 {
	saves := r.RepinCount
	if r.AggregatedPin != nil && r.AggregatedPin.AggregatedStats.Saves > saves {
		saves = r.AggregatedPin.AggregatedStats.Saves
	}
	return saves
}

// imageOrder is the size key preference, best first. Pinterest keys its images
// map by a size label ("orig", "736x", ...); when none of the known keys is
// present the largest by area is used.
var imageOrder = []string{"orig", "736x", "564x", "474x", "236x", "170x", "136x136", "60x60"}

func bestImage(images map[string]rawImage) rawImage {
	if len(images) == 0 {
		return rawImage{}
	}
	for _, k := range imageOrder {
		if img, ok := images[k]; ok && img.URL != "" {
			return img
		}
	}
	// Unknown keys: take the largest by area, breaking ties on key for stability.
	keys := make([]string, 0, len(images))
	for k := range images {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	best := rawImage{}
	for _, k := range keys {
		img := images[k]
		if img.URL != "" && img.Width*img.Height > best.Width*best.Height {
			best = img
		}
	}
	return best
}

// videoURL returns the highest resolution variant from a pin's video list, or
// "" when the pin has no video.
func videoURL(v *rawVideos) string {
	if v == nil || len(v.VideoList) == 0 {
		return ""
	}
	best := rawVideo{}
	keys := make([]string, 0, len(v.VideoList))
	for k := range v.VideoList {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		vd := v.VideoList[k]
		if vd.URL != "" && vd.Width*vd.Height >= best.Width*best.Height {
			best = vd
		}
	}
	return best.URL
}

// boardFromRaw converts one wire board into a record. A board with no id (a
// secret board, or a stub) returns nil.
func boardFromRaw(r *rawBoard) *Board {
	if r == nil || r.ID == "" {
		return nil
	}
	b := &Board{
		ID:          r.ID,
		Name:        strings.TrimSpace(r.Name),
		Slug:        boardSlug(r.URL),
		URL:         absURL(r.URL),
		Description: strings.TrimSpace(r.Description),
		Pins:        r.PinCount,
		Followers:   r.FollowerCount,
		Sections:    r.SectionCount,
		Privacy:     r.Privacy,
		Cover:       firstNonEmpty(r.ImageCoverHDURL, r.ImageThumbURL),
		Created:     parseTime(r.CreatedAt),
	}
	if r.Owner != nil {
		b.Owner = r.Owner.Username
	}
	return b
}

// boardSlug is the trailing path segment of a board URL ("/user/board/" -> "board").
func boardSlug(boardURL string) string {
	parts := strings.Split(strings.Trim(boardURL, "/"), "/")
	if len(parts) == 0 {
		return ""
	}
	return parts[len(parts)-1]
}

// userFromRaw converts one wire user into a record.
func userFromRaw(r *rawUser) *User {
	if r == nil || r.Username == "" {
		return nil
	}
	return &User{
		ID:           r.ID,
		Username:     r.Username,
		FullName:     strings.TrimSpace(r.FullName),
		Bio:          strings.TrimSpace(r.About),
		Website:      r.WebsiteURL,
		Location:     strings.TrimSpace(r.Location),
		Followers:    r.FollowerCount,
		Following:    r.FollowingCount,
		Boards:       r.BoardCount,
		Pins:         r.PinCount,
		MonthlyViews: r.MonthlyViews,
		Verified:     r.VerifiedIdentity != nil || r.IsVerifiedMerchant,
		Avatar:       firstNonEmpty(r.ImageXLURL, r.ImageMediumURL),
		URL:          BaseURL + "/" + r.Username + "/",
	}
}

// sectionFromRaw converts one wire board section into a record.
func sectionFromRaw(r *rawSection, boardID string) *Section {
	if r == nil || r.ID == "" {
		return nil
	}
	return &Section{
		ID:      r.ID,
		Title:   strings.TrimSpace(r.Title),
		Slug:    r.Slug,
		BoardID: boardID,
	}
}

// topicFromRaw converts one wire interest into a record.
func topicFromRaw(r *rawTopic) *Topic {
	if r == nil || r.ID == "" {
		return nil
	}
	return &Topic{
		ID:        r.ID,
		Name:      strings.TrimSpace(r.Name),
		Slug:      r.URLName,
		Followers: r.FollowerCount,
		URL:       BaseURL + "/ideas/" + r.URLName + "/" + r.ID + "/",
	}
}

// parseTime normalises Pinterest's "Tue, 21 Jan 2020 18:04:00 +0000" timestamps
// to RFC3339. An unparseable or empty value yields "".
func parseTime(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	for _, layout := range []string{
		"Mon, 02 Jan 2006 15:04:05 -0700",
		"Mon, 02 Jan 2006 15:04:05 MST",
		time.RFC3339,
	} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC().Format(time.RFC3339)
		}
	}
	return ""
}

// absURL turns a site-relative path into an absolute Pinterest URL, leaving an
// already absolute URL untouched.
func absURL(u string) string {
	switch {
	case u == "":
		return ""
	case strings.HasPrefix(u, "http://"), strings.HasPrefix(u, "https://"):
		return u
	case strings.HasPrefix(u, "/"):
		return BaseURL + u
	default:
		return BaseURL + "/" + u
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
