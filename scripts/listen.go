// Check current playback, fall back to the last listen and build a self-contained GitHub image.
// Run from the profile root with go run scripts/listen.go.
package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"text/template"
	"time"
	"unicode"
)

const user = "meownk"
const output = "assets/last-track.svg"

var noListen = errors.New("no recorded track yet, keeping the previous card")

type track struct{ Title, Artist, Album, VideoID string }

var validID = regexp.MustCompile(`^[a-zA-Z0-9_-]{11}$`)

// Never request a URL supplied by a scrobbler. Only keep a validated video ID.
func videoID(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil {
		return ""
	}
	var id string
	switch strings.ToLower(u.Host) {
	case "music.youtube.com", "www.youtube.com", "youtube.com", "m.youtube.com":
		if u.Path != "/watch" {
			return ""
		}
		id = u.Query().Get("v")
	case "youtu.be":
		id = strings.TrimPrefix(u.Path, "/")
	}
	if !validID.MatchString(id) {
		return ""
	}
	return id
}

func decode(r io.Reader) (track, error) {
	var d struct {
		Payload struct {
			Listens []struct {
				Metadata struct {
					Name   string `json:"track_name"`
					Artist string `json:"artist_name"`
					Album  string `json:"release_name"`
					Info   struct {
						Origin string `json:"origin_url"`
					} `json:"additional_info"`
				} `json:"track_metadata"`
			} `json:"listens"`
		} `json:"payload"`
	}
	if err := json.NewDecoder(io.LimitReader(r, 1<<20)).Decode(&d); err != nil || d.Payload.Listens == nil {
		return track{}, errors.New("invalid ListenBrainz response")
	}
	if len(d.Payload.Listens) == 0 {
		return track{}, noListen
	}
	m := d.Payload.Listens[0].Metadata
	t := track{Title: strings.TrimSpace(m.Name), Artist: strings.TrimSpace(m.Artist), Album: strings.TrimSpace(m.Album), VideoID: videoID(m.Info.Origin)}
	if t.Title == "" || t.Artist == "" {
		return track{}, errors.New("incomplete ListenBrainz track")
	}
	return t, nil
}

type fetcher func(string, int64) ([]byte, error)

var client = &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func get(endpoint string, limit int64) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "MayankProfile/1.0 (https://github.com/mayankdev-oss/mayankdev-oss)")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("%s returned HTTP %d", req.URL.Host, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if int64(len(body)) > limit {
		return nil, errors.New("response too large")
	}
	return body, err
}

var metaTags = regexp.MustCompile(`(?i)<meta\s+[^>]{1,1000}>`)
var attribute = regexp.MustCompile(`(?i)\b(property|content)\s*=\s*["']([^"']+)["']`)
var artPath = regexp.MustCompile(`^/[A-Za-z0-9_./-]+$`)

// Only request a bounded square rendition from YouTube's artwork hosts.
func coverURL(page []byte) string {
	for _, tag := range metaTags.FindAll(page, -1) {
		attrs := map[string]string{}
		for _, a := range attribute.FindAllSubmatch(tag, -1) {
			attrs[strings.ToLower(string(a[1]))] = html.UnescapeString(string(a[2]))
		}
		if attrs["property"] != "og:image" {
			continue
		}
		u, err := url.Parse(attrs["content"])
		if err != nil || u.Scheme != "https" || u.User != nil {
			continue
		}
		switch u.Host {
		case "yt3.googleusercontent.com", "lh3.googleusercontent.com", "yt3.ggpht.com":
			path, _, _ := strings.Cut(u.Path, "=")
			if artPath.MatchString(path) && !strings.Contains(path, "..") {
				return "https://" + u.Host + path + "=w180-h180-l90-rj"
			}
		}
	}
	return ""
}

type artwork struct{ URI, Accent, Kind string }

const maxImage = 700000

func parseArt(b []byte, kind string) (artwork, bool) {
	if len(b) > maxImage {
		return artwork{}, false
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil || (format != "jpeg" && format != "png") || cfg.Width < 160 || cfg.Height < 144 || cfg.Width > 1920 || cfg.Height > 1920 {
		return artwork{}, false
	}
	img, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return artwork{}, false
	}
	// Sample colorful midtones from the square shown on the sleeve.
	size := min(cfg.Width, cfg.Height)
	var tones [8]struct{ r, g, b, weight float64 }
	for y := 0; y < size; y += max(size/32, 1) {
		for x := 0; x < size; x += max(size/32, 1) {
			rr, gg, bb, _ := img.At(x+(cfg.Width-size)/2, y+(cfg.Height-size)/2).RGBA()
			a, c, d := float64(rr>>8), float64(gg>>8), float64(bb>>8)
			weight := max(a, c, d) - min(a, c, d)
			if weight < 20 {
				continue
			}
			// Bucket by hue so complementary colors do not average out to gray.
			bin := 0
			if a < c {
				bin += 1
			}
			if a < d {
				bin += 2
			}
			if c < d {
				bin += 4
			}
			tone := &tones[bin]
			weight *= weight
			tone.r += a * weight
			tone.g += c * weight
			tone.b += d * weight
			tone.weight += weight
		}
	}
	best := tones[0]
	for _, v := range tones[1:] {
		if v.weight > best.weight {
			best = v
		}
	}
	accent := "#78EBD2"
	hi, lo := max(best.r, best.g, best.b), min(best.r, best.g, best.b)
	if hi > lo {
		tone := func(v float64) int { return int(133 + 121*(v-lo)/(hi-lo)) }
		accent = fmt.Sprintf("#%02x%02x%02x", tone(best.r), tone(best.g), tone(best.b))
	}
	return artwork{"data:image/" + format + ";base64," + base64.StdEncoding.EncodeToString(b), accent, kind}, true
}

// Reuse embedded album art on repeats, but retry thumbnails for a better cover.
var cached = regexp.MustCompile(`data-yt="([a-zA-Z0-9_-]{11})" data-kind="cover"[^>]*xlink:href="data:image/(?:jpeg|png);base64,([A-Za-z0-9+/=]+)"`)

func lookup(id string, previous []byte, fetch fetcher) artwork {
	fallback := artwork{Accent: "#78EBD2"}
	if !validID.MatchString(id) {
		return fallback
	}
	if m := cached.FindSubmatch(previous); m != nil && string(m[1]) == id {
		if b, err := base64.StdEncoding.DecodeString(string(m[2])); err == nil {
			if a, ok := parseArt(b, "cover"); ok {
				return a
			}
		}
	}
	if page, err := fetch("https://music.youtube.com/watch?v="+id, 2<<20); err == nil {
		if src := coverURL(page); src != "" {
			if b, err := fetch(src, maxImage); err == nil {
				if a, ok := parseArt(b, "cover"); ok {
					return a
				}
			}
		}
	}
	// An art track's wide thumbnail normally has a centered square sleeve.
	for _, resolution := range []string{"mqdefault", "maxresdefault"} {
		if b, err := fetch("https://i.ytimg.com/vi/"+id+"/"+resolution+".jpg", maxImage); err == nil {
			if a, ok := parseArt(b, "thumbnail"); ok {
				return a
			}
		}
	}
	return fallback
}

// SVG sizes deliberately match a desktop player strip and a legible phone layout.
var card = template.Must(template.New("player").Parse(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="{{.Width}}" height="56" viewBox="0 0 {{.Width}} 56" role="img" aria-labelledby="track">
<title id="track">{{.Description}}</title>
<defs>
 <linearGradient id="panel"><stop stop-color="#20212a"/><stop offset=".6" stop-color="#15161d"/><stop offset="1" stop-color="#101119"/></linearGradient>
 <linearGradient id="glow"><stop stop-color="{{.Accent}}" stop-opacity=".23"/><stop offset=".5" stop-color="{{.Accent}}" stop-opacity=".015"/><stop offset="1" stop-color="{{.Accent}}" stop-opacity=".06"/></linearGradient>
 <clipPath id="sleeve"><rect x="7" y="6" width="44" height="44" rx="5"/></clipPath>
 <clipPath id="lines"><rect x="61" width="{{.Space}}" height="56"/></clipPath>
</defs>
<style>
 text{font-family:system-ui,-apple-system,"Segoe UI",Arial,sans-serif}
 .small{font:600 12px monospace;letter-spacing:1px}
 @keyframes beat{from{transform:scaleY(.38)}to{transform:scaleY(1)}}
 .eq rect{transform-origin:0 28px;animation:beat .64s ease-in-out infinite alternate}
 .eq rect:nth-child(2n){animation-delay:-.42s;animation-duration:.49s}
 .eq rect:nth-child(3n){animation-delay:-.24s;animation-duration:.81s}
 .eq rect:nth-child(5n){animation-delay:-.3s;animation-duration:.67s}
 @media(prefers-reduced-motion:reduce){.eq rect{animation:none}}
</style>
<rect x=".5" y=".5" width="{{.Inner}}" height="55" rx="8" fill="url(#panel)"/>
<rect x=".5" y=".5" width="{{.Inner}}" height="55" rx="8" fill="url(#glow)" stroke="#adbfdc" stroke-opacity=".24"/>
<g clip-path="url(#sleeve)">
<rect x="7" y="6" width="44" height="44" fill="#151828"/>
{{if .URI}}<image data-yt="{{.ID}}" data-kind="{{.Kind}}" x="7" y="6" width="44" height="44" preserveAspectRatio="xMidYMid slice" xlink:href="{{.URI}}"/>{{else}}
<path fill="{{.Accent}}" d="M25 19l15-3v16a4 3 0 1 1-2-3v-8l-11 2v12a4 3 0 1 1-2-3Z"/>
{{end}}</g>
<g clip-path="url(#lines)">
 <text x="64" y="24" font-size="{{.Font}}" font-weight="700" fill="#fff">{{.Title}}</text>
 <text x="64" y="44" font-size="{{.ArtistFont}}" fill="#dedfea">{{.Artist}}{{if .Album}}<tspan fill="#bfc2d2"> · {{.Album}}</tspan>{{end}}</text>
</g>
{{if not .Mobile}}
<g transform="translate(548 0)" fill="{{.Accent}}" {{if .Playing}}class="eq"{{else}}opacity=".55"{{end}}>
 {{range .Bars}}<rect x="{{.X}}" y="{{.Y}}" width="3" height="{{.H}}" rx="1.5"/>{{end}}
</g>
<path d="M710 12v32" stroke="#fff" stroke-opacity=".16"/>
{{end}}
<g transform="translate({{.Right}} 0)">
{{if .ID}}<g transform="translate(0 28)"><circle r="13" fill="#fa3154"/><circle r="8" fill="none" stroke="white"/><path d="M-2.5 -4.7L5 0L-2.5 4.7Z" fill="#fff"/></g>{{else}}<circle r="6" cy="28" fill="{{.Accent}}"/>{{end}}
<text class="small" x="23" y="23" fill="{{.Accent}}">{{.Status}}</text>
<text x="23" y="43" font-size="14" font-weight="550" fill="#ececf4">{{if .Playing}}{{.Time}}{{else}}{{if .ID}}YouTube Music{{else}}ListenBrainz{{end}}{{end}}</text>
</g></svg>
`))

var featured = regexp.MustCompile(`(?i)^(.+?)\s+[([](?:feat\.?|ft\.?)\s+([^()\[\]]+)[)\]]$`)

// Keep the song title prominent and put featured performers beside the artist.
func credits(t track) (string, string) {
	if m := featured.FindStringSubmatch(t.Title); m != nil {
		artist := t.Artist
		if !strings.Contains(strings.ToLower(artist), strings.ToLower(m[2])) {
			artist += " feat. " + m[2]
		}
		return m[1], artist
	}
	return t.Title, t.Artist
}

func fit(s string, maxSize, minSize, width int) (string, int) {
	// Estimate glyph widths in hundredths of an em, allowing for wide scripts.
	used := 0
	var b strings.Builder
	for _, r := range strings.Join(strings.Fields(s), " ") {
		if !unicode.IsPrint(r) {
			continue
		}
		units := 61
		switch {
		case strings.ContainsRune(" il.,’!|:;", r):
			units = 32
		case r >= 0x2e80 || strings.ContainsRune("MW@%wm", r):
			units = 103
		case unicode.IsUpper(r):
			units = 76
		}
		if (used+units+100)*minSize > width*100 {
			b.WriteRune('…')
			used += 100
			break
		}
		used += units
		b.WriteRune(r)
	}
	return html.EscapeString(b.String()), min(maxSize, width*100/max(used, 1))
}

func latest(fetch fetcher) (track, bool, error) {
	base := "https://api.listenbrainz.org/1/user/" + url.PathEscape(user)
	if data, err := fetch(base+"/playing-now", 1<<20); err == nil {
		var state struct {
			Payload struct {
				Playing bool `json:"playing_now"`
			} `json:"payload"`
		}
		if json.Unmarshal(data, &state) == nil && state.Payload.Playing {
			if t, err := decode(bytes.NewReader(data)); err == nil {
				return t, true, nil
			}
		}
	}
	data, err := fetch(base+"/listens?count=1", 1<<20)
	if err != nil {
		return track{}, false, err
	}
	t, err := decode(bytes.NewReader(data))
	return t, false, err
}

func render(t track, art artwork) string { return player(t, art, false, false, time.Time{}) }

type bar struct{ X, Y, H int }

func player(t track, art artwork, playing, mobile bool, at time.Time) string {
	title, artist := credits(t)
	status, description := "LAST PLAYED", "Last played"
	stamp := at.In(time.FixedZone("IST", 19800)).Format("15:04 IST")
	if playing {
		status = "PLAYING AT"
		description = "Playing at " + stamp
	}
	description += " · " + title + " · " + artist
	if t.Album != "" {
		description += " · " + t.Album
	}
	width, space, right := 900, 470, 740
	if mobile {
		width, space, right = 438, 222, 305
	}
	displayTitle, font := fit(title, 18, 15, space-6)
	if strings.HasSuffix(displayTitle, "…") {
		if short, _, ok := strings.Cut(title, " ("); ok && short != "" {
			displayTitle, font = fit(short, 18, 15, space-6)
		}
	}
	displayArtist, af := fit(artist, 15, 14, space-6)
	album := ""
	if t.Album != "" && !strings.EqualFold(t.Album, title) && !strings.EqualFold(t.Album, t.Title) && !mobile {
		if combined, _ := fit(artist+" · "+t.Album, 15, 15, space-6); !strings.HasSuffix(combined, "…") {
			album = html.EscapeString(t.Album)
		}
	}
	bars := []bar{}
	for i, h := range []int{4, 8, 12, 6, 16, 24, 10, 20, 14, 6, 10, 18, 26, 14, 10, 6, 12, 16, 8, 6, 12, 22, 30, 20, 10, 16, 12, 8, 4} {
		bars = append(bars, bar{5 * i, 28 - h/2, h})
	}
	var result strings.Builder
	err := card.Execute(&result, struct {
		artwork
		ID, Title, Artist, Album, Description, Status, Time string
		Font, ArtistFont, Width, Inner, Space, Right        int
		Playing, Mobile                                     bool
		Bars                                                []bar
	}{art, t.VideoID, displayTitle, displayArtist, album, html.EscapeString(description), status, stamp, font, af, width, width - 1, space, right, playing, mobile, bars})
	if err != nil {
		panic(err)
	}
	return result.String()
}

func main() {
	t, playing, err := latest(get)
	if errors.Is(err, noListen) {
		fmt.Println(err)
		return
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	now := time.Now()
	previous, _ := os.ReadFile(output)
	art := lookup(t.VideoID, previous, get)
	fmt.Printf("Current playback: %t, artwork: %s\n", playing, art.Kind)
	for _, mobile := range []bool{false, true} {
		file := output
		if mobile {
			file = "assets/mobile.svg"
		}
		if err := os.WriteFile(file, []byte(player(t, art, playing, mobile, now)), 0644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}
