package pinterest

// This file holds two kinds of struct. The exported records (Pin, Board, User,
// Topic, Section, Ref) are what the commands emit: their json tags name the
// fields a reader sees, kit:"id" marks the key the record store upserts on, and
// table:",truncate" keeps wide text from blowing up a terminal table. The
// unexported raw* structs mirror Pinterest's wire JSON and are mapped into the
// records in parse.go.

// Pin is one saved image or video.
type Pin struct {
	ID            string `json:"id" kit:"id"`
	Type          string `json:"type,omitempty"`
	Title         string `json:"title,omitempty" table:",truncate"`
	Description   string `json:"description,omitempty" table:",truncate"`
	Link          string `json:"link,omitempty" table:",truncate"`
	URL           string `json:"url"`
	Image         string `json:"image,omitempty" table:",truncate"`
	ImageWidth    int    `json:"image_width,omitempty"`
	ImageHeight   int    `json:"image_height,omitempty"`
	DominantColor string `json:"dominant_color,omitempty"`
	IsVideo       bool   `json:"is_video,omitempty"`
	Video         string `json:"video,omitempty" table:",truncate"`
	AltText       string `json:"alt_text,omitempty" table:",truncate"`
	Pinner        string `json:"pinner,omitempty"`
	Board         string `json:"board,omitempty"`
	Saves         int64  `json:"saves,omitempty"`
	Comments      int64  `json:"comments,omitempty"`
	Created       string `json:"created,omitempty"`
}

// Board is a collection of pins owned by a user.
type Board struct {
	ID          string `json:"id" kit:"id"`
	Name        string `json:"name"`
	Slug        string `json:"slug,omitempty"`
	URL         string `json:"url"`
	Owner       string `json:"owner,omitempty"`
	Description string `json:"description,omitempty" table:",truncate"`
	Pins        int    `json:"pins,omitempty"`
	Followers   int64  `json:"followers,omitempty"`
	Sections    int    `json:"sections,omitempty"`
	Privacy     string `json:"privacy,omitempty"`
	Cover       string `json:"cover,omitempty" table:",truncate"`
	Created     string `json:"created,omitempty"`
}

// User is a public profile.
type User struct {
	ID           string `json:"id" kit:"id"`
	Username     string `json:"username"`
	FullName     string `json:"full_name,omitempty"`
	Bio          string `json:"bio,omitempty" table:",truncate"`
	Website      string `json:"website,omitempty" table:",truncate"`
	Location     string `json:"location,omitempty"`
	Followers    int64  `json:"followers,omitempty"`
	Following    int64  `json:"following,omitempty"`
	Boards       int    `json:"boards,omitempty"`
	Pins         int64  `json:"pins,omitempty"`
	MonthlyViews int64  `json:"monthly_views,omitempty"`
	Verified     bool   `json:"verified,omitempty"`
	Avatar       string `json:"avatar,omitempty" table:",truncate"`
	URL          string `json:"url"`
}

// Topic is one trending interest, the seed for `pin topic <slug>`.
type Topic struct {
	ID        string `json:"id" kit:"id"`
	Name      string `json:"name"`
	Slug      string `json:"slug,omitempty"`
	Followers int64  `json:"followers,omitempty"`
	URL       string `json:"url"`
}

// Section is a named division within a board.
type Section struct {
	ID      string `json:"id" kit:"id"`
	Title   string `json:"title"`
	Slug    string `json:"slug,omitempty"`
	BoardID string `json:"board_id,omitempty"`
	Pins    int    `json:"pins,omitempty"`
}

// Ref is the result of `pin id`: the canonical (kind, id) a reference resolves
// to, plus the live URL, all without touching the network.
type Ref struct {
	Input string `json:"input"`
	Kind  string `json:"kind"`
	ID    string `json:"id"`
	URL   string `json:"url"`
}

// --- wire structs (Pinterest JSON) ---

type rawImage struct {
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type rawVideo struct {
	URL      string  `json:"url"`
	Width    int     `json:"width"`
	Height   int     `json:"height"`
	Duration float64 `json:"duration"`
}

type rawVideos struct {
	VideoList map[string]rawVideo `json:"video_list"`
}

type rawUserBrief struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	FullName string `json:"full_name"`
}

type rawBoardBrief struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

type rawAggStats struct {
	Saves int64 `json:"saves"`
}

type rawAgg struct {
	AggregatedStats rawAggStats `json:"aggregated_stats"`
}

type rawPin struct {
	ID            string              `json:"id"`
	Type          string              `json:"type"`
	Title         string              `json:"title"`
	GridTitle     string              `json:"grid_title"`
	Description   string              `json:"description"`
	AutoAltText   string              `json:"auto_alt_text"`
	Link          string              `json:"link"`
	DominantColor string              `json:"dominant_color"`
	IsVideo       bool                `json:"is_video"`
	StoryPinCount int                 `json:"story_pin_data_id_count"`
	RepinCount    int64               `json:"repin_count"`
	CommentCount  int64               `json:"comment_count"`
	CreatedAt     string              `json:"created_at"`
	Images        map[string]rawImage `json:"images"`
	Pinner        *rawUserBrief       `json:"pinner"`
	Board         *rawBoardBrief      `json:"board"`
	Videos        *rawVideos          `json:"videos"`
	AggregatedPin *rawAgg             `json:"aggregated_pin_data"`
}

type rawBoard struct {
	ID              string        `json:"id"`
	Name            string        `json:"name"`
	URL             string        `json:"url"`
	Description     string        `json:"description"`
	Category        string        `json:"category"`
	PinCount        int           `json:"pin_count"`
	FollowerCount   int64         `json:"follower_count"`
	SectionCount    int           `json:"section_count"`
	Privacy         string        `json:"privacy"`
	ImageCoverHDURL string        `json:"image_cover_hd_url"`
	ImageThumbURL   string        `json:"image_thumbnail_url"`
	CreatedAt       string        `json:"created_at"`
	Owner           *rawUserBrief `json:"owner"`
}

type rawUser struct {
	ID                 string `json:"id"`
	Username           string `json:"username"`
	FullName           string `json:"full_name"`
	About              string `json:"about"`
	WebsiteURL         string `json:"website_url"`
	Location           string `json:"location"`
	FollowerCount      int64  `json:"follower_count"`
	FollowingCount     int64  `json:"following_count"`
	BoardCount         int    `json:"board_count"`
	PinCount           int64  `json:"pin_count"`
	MonthlyViews       int64  `json:"monthly_pageviews"`
	VerifiedIdentity   any    `json:"verified_identity"`
	IsVerifiedMerchant bool   `json:"is_verified_merchant"`
	ImageMediumURL     string `json:"image_medium_url"`
	ImageXLURL         string `json:"image_xlarge_url"`
}

type rawSection struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Slug  string `json:"slug"`
	Type  string `json:"type"`
}

type rawTopic struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	URLName       string `json:"url_name"`
	FollowerCount int64  `json:"follower_count"`
}
