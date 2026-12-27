package main

import (
	"bytes"
	"encoding/xml"
	"errors"
	"image"
	"image/png"
	"strings"
	"testing"
)

func TestRecordedTrack(t *testing.T) {
	data := `{"payload":{"listens":[{"track_metadata":{"track_name":"First <record>","artist_name":"A & B","release_name":"Side A","additional_info":{"origin_url":"https://music.youtube.com/watch?v=Abc_dEF-123&list=test"}}},{"track_metadata":{"track_name":"Older","artist_name":"Other"}}]}}`
	got, err := decode(strings.NewReader(data))
	if err != nil || got != (track{"First <record>", "A & B", "Side A", "Abc_dEF-123"}) {
		t.Fatal(got, err)
	}
	var node struct {
		Title string `xml:"title"`
	}
	if err := xml.Unmarshal([]byte(render(got, artwork{Accent: "#fff"})), &node); err != nil || node.Title != "Last played · First <record> · A & B · Side A" {
		t.Fatal(err, node)
	}
}
func TestUnavailable(t *testing.T) {
	if _, err := decode(strings.NewReader(`{"payload":{"listens":[]}}`)); !errors.Is(err, noListen) {
		t.Fatal(err)
	}
	for _, v := range []string{"{}", "invalid", `{"payload":{"listens":[{"track_metadata":{"track_name":"X"}}]}}`} {
		if _, err := decode(strings.NewReader(v)); err == nil || errors.Is(err, noListen) {
			t.Fatal("unexpected success")
		}
	}
}
func TestOrigin(t *testing.T) {
	for _, s := range []string{"https://youtu.be/Abc_dEF-123?si=any", "https://www.youtube.com/watch?v=Abc_dEF-123"} {
		if videoID(s) != "Abc_dEF-123" {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"https://music.youtube.com.evil.invalid/watch?v=Abc_dEF-123", "https://music.youtube.com@other.invalid/watch?v=Abc_dEF-123", "https://youtu.be/../../notes", "https://music.youtube.com/watch?v=bad"} {
		if videoID(s) != "" {
			t.Fatal(s)
		}
	}
	if coverURL([]byte(`<meta property="og:image" content="https://example.org/pic.jpg">`)) != "" {
		t.Fatal("untrusted host")
	}
}
func TestCoverAndCache(t *testing.T) {
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 200, 200))); err != nil {
		t.Fatal(err)
	}
	fetch := func(url string, limit int64) ([]byte, error) {
		switch url {
		case "https://music.youtube.com/watch?v=Abc_dEF-123":
			return []byte(`<meta content="https://lh3.googleusercontent.com/abc123=w512" property="og:image">`), nil
		case "https://lh3.googleusercontent.com/abc123=w360-h360-l90-rj":
			return b.Bytes(), nil
		default:
			t.Fatal(url)
			return nil, nil
		}
	}
	tr := track{Title: "Song", Artist: "Artist", VideoID: "Abc_dEF-123"}
	art := lookup(tr.VideoID, nil, fetch)
	if art.Kind != "cover" || !strings.HasPrefix(art.URI, "data:image/png;base64,") {
		t.Fatal("missing cover")
	}
	card := []byte(render(tr, art))
	if got := lookup(tr.VideoID, card, nil); got != art {
		t.Fatal("repeat should use cached art")
	}
	tries := 0
	fallback := func(url string, _ int64) ([]byte, error) {
		tries++
		if strings.HasSuffix(url, "mqdefault.jpg") {
			return b.Bytes(), nil
		}
		return nil, errors.New("unavailable")
	}
	if got := lookup("Abc_dEF-124", card, fallback); got.Kind != "thumbnail" || tries != 3 {
		t.Fatal("wrong cover or fallback order")
	}
	if got := lookup("", card, nil); got.URI != "" {
		t.Fatal("must not reuse unrelated art")
	}
}
func TestBrokenArt(t *testing.T) {
	broken := func(string, int64) ([]byte, error) { return []byte("invalid jpg"), nil }
	empty := lookup("Abc_dEF-123", nil, broken)
	s := render(track{Title: "No cover", Artist: "Artist"}, empty)
	if strings.Contains(s, "<image ") || !strings.Contains(s, "No cover") || strings.Contains(s, "YouTube Music") {
		t.Fatal("incorrect fallback")
	}
}
func TestText(t *testing.T) {
	title, artist := credits(track{Title: "Stereo Hearts (feat. Adam Levine)", Artist: "Gym Class Heroes"})
	if title != "Stereo Hearts" || artist != "Gym Class Heroes feat. Adam Levine" {
		t.Fatal(title, artist)
	}
	if s, size := fit(strings.Repeat("音", 100), 35, 24, 480); !strings.HasSuffix(s, "…") || size != 24 {
		t.Fatal(s, size)
	}
}

func TestCompactBar(t *testing.T) {
	tr := track{Title: "Echo", Artist: "A · B", Album: "Up & Down"}
	svg := render(tr, artwork{})
	if !strings.Contains(svg, `viewBox="0 0 760 104"`) || !strings.Contains(svg, " · Up &amp; Down</tspan>") {
		t.Fatal("missing compact bar or incorrect album credits")
	}
	tr.Title = "Echo (" + strings.Repeat("Live ", 25) + "Mix)"
	tr.Album = strings.Repeat("Album", 25)
	svg = render(tr, artwork{})
	if !strings.Contains(svg, tr.Title) || !strings.Contains(svg, ">Echo</text>") || strings.Contains(svg, "<tspan") {
		t.Fatal("preserve full credits in accessible title and keep visible metadata short")
	}
}
