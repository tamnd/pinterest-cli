package pinterest

import (
	"encoding/json"
	"testing"
)

func TestPinFromRaw(t *testing.T) {
	r := &rawPin{
		ID:          "123",
		GridTitle:   "Grid title",
		Title:       "Longer title",
		Description: "  a pin  ",
		Link:        "https://example.com/source",
		AutoAltText: "alt",
		RepinCount:  10,
		Images: map[string]rawImage{
			"236x": {URL: "small.jpg", Width: 236, Height: 200},
			"orig": {URL: "orig.jpg", Width: 1000, Height: 800},
		},
		Pinner:        &rawUserBrief{Username: "alice"},
		Board:         &rawBoardBrief{Name: "Ideas"},
		AggregatedPin: &rawAgg{AggregatedStats: rawAggStats{Saves: 42}},
	}
	p := pinFromRaw(r)
	if p == nil {
		t.Fatal("pinFromRaw returned nil")
	}
	if p.Title != "Grid title" {
		t.Errorf("Title = %q, want grid_title to win", p.Title)
	}
	if p.Image != "orig.jpg" {
		t.Errorf("Image = %q, want orig.jpg (largest)", p.Image)
	}
	if p.Description != "a pin" {
		t.Errorf("Description = %q, want trimmed", p.Description)
	}
	if p.Pinner != "alice" || p.Board != "Ideas" {
		t.Errorf("pinner/board = %q/%q", p.Pinner, p.Board)
	}
	if p.Saves != 42 {
		t.Errorf("Saves = %d, want 42 (aggregated wins)", p.Saves)
	}
	if p.URL != BaseURL+"/pin/123/" {
		t.Errorf("URL = %q", p.URL)
	}
}

func TestPinFromRawVideo(t *testing.T) {
	r := &rawPin{
		ID: "9",
		Videos: &rawVideos{VideoList: map[string]rawVideo{
			"V_720P": {URL: "hd.mp4", Width: 720, Height: 1280},
			"V_EXP3": {URL: "sd.mp4", Width: 240, Height: 426},
		}},
	}
	p := pinFromRaw(r)
	if !p.IsVideo {
		t.Error("IsVideo = false, want true")
	}
	if p.Video != "hd.mp4" {
		t.Errorf("Video = %q, want the largest variant", p.Video)
	}
}

func TestPinFromRawNilOnNoID(t *testing.T) {
	if pinFromRaw(&rawPin{}) != nil {
		t.Error("pinFromRaw of an id-less pin should be nil")
	}
}

func TestBestImageFallback(t *testing.T) {
	// No known size key: the largest by area wins.
	img := bestImage(map[string]rawImage{
		"weird_a": {URL: "a.jpg", Width: 100, Height: 100},
		"weird_b": {URL: "b.jpg", Width: 400, Height: 400},
	})
	if img.URL != "b.jpg" {
		t.Errorf("bestImage fallback = %q, want b.jpg", img.URL)
	}
}

func TestParseTime(t *testing.T) {
	got := parseTime("Tue, 21 Jan 2020 18:04:00 +0000")
	if got != "2020-01-21T18:04:00Z" {
		t.Errorf("parseTime = %q", got)
	}
	if parseTime("") != "" || parseTime("garbage") != "" {
		t.Error("parseTime should yield empty on bad input")
	}
}

func TestDecodePins(t *testing.T) {
	// Bare array (feed shape).
	arr := decodePins(json.RawMessage(`[{"id":"1"},{"id":"2"}]`))
	if len(arr) != 2 {
		t.Fatalf("array decode got %d pins", len(arr))
	}
	// Object with results (search shape).
	res := decodePins(json.RawMessage(`{"results":[{"id":"3"}]}`))
	if len(res) != 1 || res[0].ID != "3" {
		t.Fatalf("results decode = %+v", res)
	}
	// Garbage yields nothing, not a panic.
	if decodePins(json.RawMessage(`"oops"`)) != nil {
		t.Error("garbage should decode to nil")
	}
}

func TestIsEndBookmark(t *testing.T) {
	for _, b := range []string{"", "-end-", "Y2JOb25lallthings"} {
		if !isEndBookmark(b) {
			t.Errorf("isEndBookmark(%q) = false, want true", b)
		}
	}
	if isEndBookmark("realbookmark") {
		t.Error("a real bookmark should not be an end sentinel")
	}
}

func TestCacheKeyIgnoresCacheBuster(t *testing.T) {
	a := cacheKey("https://www.pinterest.com/resource/X/get/?data=1&_=111")
	b := cacheKey("https://www.pinterest.com/resource/X/get/?data=1&_=222")
	if a != b {
		t.Error("cache key should ignore the _ cache buster")
	}
}

func TestExtractBootstrap(t *testing.T) {
	html := []byte(`<html><script>__PWS_DATA__ = {"props":{"a":"b}c"}};</script></html>`)
	raw, err := extractBootstrap(html)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("extracted blob did not parse: %v", err)
	}
}
