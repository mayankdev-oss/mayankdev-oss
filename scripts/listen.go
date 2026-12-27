// Fetch the last recorded listen and build a self-contained GitHub image.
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

var client = &http.Client{Timeout: 35 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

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
				return "https://" + u.Host + path + "=w360-h360-l90-rj"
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
	for _, resolution := range []string{"maxresdefault", "mqdefault"} {
		if b, err := fetch("https://i.ytimg.com/vi/"+id+"/"+resolution+".jpg", maxImage); err == nil {
			if a, ok := parseArt(b, "thumbnail"); ok {
				return a
			}
		}
	}
	return fallback
}

// All dynamic strings are either XML escaped, generated locally or validated above.
var card = template.Must(template.New("sleeve").Parse(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="760" height="104" viewBox="0 0 760 104" role="img" aria-labelledby="track">
<title id="track">{{.Description}}</title>
<defs>
 <linearGradient id="panel" x2="1" y2="1"><stop stop-color="#252136"/><stop offset="1" stop-color="#0a0c19"/></linearGradient>
 <radialGradient id="glow" cx=".15" cy=".08" r=".91"><stop stop-color="{{.Accent}}" stop-opacity=".40"/><stop offset=".48" stop-color="{{.Accent}}" stop-opacity=".10"/><stop offset="1" stop-color="{{.Accent}}" stop-opacity="0"/></radialGradient>
 <linearGradient id="edge" x2=".8" y2="1"><stop stop-color="{{.Accent}}" stop-opacity=".8"/><stop offset="1" stop-color="#fff" stop-opacity=".10"/></linearGradient>
 <radialGradient id="vinyl"><stop stop-color="#0b0a12"/><stop offset=".72" stop-color="#1c1b23"/><stop offset=".94" stop-color="#090911"/><stop offset="1" stop-color="#24222a"/></radialGradient>
 <linearGradient id="gloss" x1="0" x2="1" y1=".15" y2=".85"><stop stop-color="#fff" stop-opacity="0"/><stop offset=".38" stop-color="#fff" stop-opacity="0"/><stop offset=".50" stop-color="#fff" stop-opacity=".20"/><stop offset=".63" stop-color="#fff" stop-opacity="0"/></linearGradient>
 <clipPath id="sleeve"><rect x="18" y="18" width="160" height="160" rx="9"/></clipPath>
 <clipPath id="lines"><rect x="132" y="10" width="433" height="84"/></clipPath>
</defs>
<style>
 text{font-family:system-ui,-apple-system,"Segoe UI",Arial,sans-serif}
 .small{font:700 14px monospace;letter-spacing:1.5px}
 @keyframes spin{to{transform:rotate(360deg)}}
 .spin{transform-origin:149px 98px;animation:spin 9s linear infinite}
 @keyframes beat{from{transform:scaleY(.28)}to{transform:scaleY(1)}}
 .eq rect{transform-origin:0 36px;animation:beat .64s ease-in-out infinite alternate}
 .eq rect:nth-child(2n){animation-delay:-.42s;animation-duration:.49s}
 .eq rect:nth-child(3n){animation-delay:-.24s;animation-duration:.81s}
 @media(prefers-reduced-motion:reduce){.spin,.eq rect{animation:none}}
</style>
<rect x="1" y="1" width="758" height="102" rx="14" fill="url(#panel)"/>
<rect x="1" y="1" width="758" height="102" rx="14" fill="url(#glow)" stroke="url(#edge)" stroke-width="1.5"/>
<g transform="translate(2 3) scale(.5)">
<circle cx="150" cy="102" r="77" opacity=".35"/>
<circle cx="149" cy="98" r="76" fill="url(#vinyl)" stroke="#080815" stroke-width="2"/>
<g fill="none" stroke="#777482" stroke-width=".7" opacity=".43">
 {{range .Grooves}}<circle cx="149" cy="98" r="{{.}}"/>{{end}}
</g>
<circle class="spin" cx="149" cy="98" r="73" fill="url(#gloss)"/>
<circle cx="149" cy="98" r="32" fill="{{.Accent}}"/>
<rect x="18" y="22" width="163" height="160" rx="10" fill="#060817" opacity=".50"/>
<g clip-path="url(#sleeve)">
<rect x="18" y="18" width="160" height="160" fill="#121327"/>
{{if .URI}}<image data-yt="{{.ID}}" data-kind="{{.Kind}}" x="18" y="18" width="160" height="160" preserveAspectRatio="xMidYMid slice" xlink:href="{{.URI}}"/>{{else}}
<circle cx="98" cy="98" r="57" fill="#242940"/><circle cx="98" cy="98" r="51" fill="none" stroke="#454967"/>
<path fill="{{.Accent}}" d="M85 73l47-10v49a12 10 0 1 1-7-9V80l-33 7v33a12 10 0 1 1-7-9Z"/>
{{end}}</g>
<rect x="18.5" y="18.5" width="159" height="159" rx="9" fill="none" stroke="#fff" opacity=".26"/>
</g>
<g clip-path="url(#lines)">
 <text x="134" y="46" font-size="{{.Font}}" font-weight="730" letter-spacing="-.4" fill="#fff">{{.Title}}</text>
 <text x="135" y="76" font-size="{{.ArtistFont}}" font-weight="500" fill="#efeef8">{{.Artist}}{{if .Album}}<tspan fill="{{.Accent}}"> · {{.Album}}</tspan>{{end}}</text>
</g>
<path d="M575 26v52" stroke="#fff" stroke-opacity=".15"/>
<g class="eq" fill="{{.Accent}}">
 <rect x="597" y="30" width="4" height="12" rx="2"/><rect x="604" y="25" width="4" height="22" rx="2"/><rect x="611" y="23" width="4" height="26" rx="2"/><rect x="618" y="27" width="4" height="18" rx="2"/><rect x="625" y="29" width="4" height="14" rx="2"/>
</g>
<text class="small" x="639" y="41" fill="{{.Accent}}">LAST PLAYED</text>
{{if .ID}}<g transform="translate(610 68)"><circle r="10" fill="#ff334e"/><circle r="6.5" fill="none" stroke="white"/><path d="M-2 -4L4 0L-2 4Z" fill="white"/></g><text x="629" y="73" font-size="16" font-weight="600" fill="#fff" opacity=".88">YouTube Music</text>{{else}}<text x="666" text-anchor="middle" y="73" font-size="16" fill="#fff">ListenBrainz</text>{{end}}
</svg>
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

func render(t track, art artwork) string {
	title, artist := credits(t)
	description := "Last played · " + title + " · " + artist
	if t.Album != "" {
		description += " · " + t.Album
	}
	// Prefer the song and artist on a compact display. The accessible title retains full credits.
	displayTitle, font := fit(title, 28, 20, 423)
	if strings.HasSuffix(displayTitle, "…") {
		if short, _, found := strings.Cut(title, " ("); found && short != "" {
			displayTitle, font = fit(short, 28, 20, 423)
		}
	}
	displayArtist, af := fit(artist, 21, 17, 422)
	album := ""
	if t.Album != "" && !strings.EqualFold(t.Album, title) && !strings.HasSuffix(displayArtist, "…") {
		combined, sz := fit(artist+" · "+t.Album, 20, 17, 422)
		if !strings.HasSuffix(combined, "…") {
			album = html.EscapeString(t.Album)
			af = sz
		}
	}
	var result strings.Builder
	err := card.Execute(&result, struct {
		artwork
		ID, Title, Artist, Album, Description string
		Font, ArtistFont                      int
		Grooves                               []int
	}{art, t.VideoID, displayTitle, displayArtist, album, html.EscapeString(description), font, af, []int{36, 39, 42, 45, 48, 51, 54, 57, 60, 63, 66, 69, 72}})
	if err != nil {
		panic(err)
	}
	return result.String()
}

func main() {
	b, err := get("https://api.listenbrainz.org/1/user/"+url.PathEscape(user)+"/listens?count=1", 1<<20)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	t, err := decode(bytes.NewReader(b))
	if errors.Is(err, noListen) {
		fmt.Println(err)
		return
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	previous, _ := os.ReadFile(output)
	art := lookup(t.VideoID, previous, get)
	if art.URI == "" {
		fmt.Println("No usable cover returned. Rendering a music note.")
	} else {
		fmt.Println("Embedded YouTube Music", art.Kind)
	}
	svg := render(t, art)
	if string(previous) == svg {
		return
	}
	if err := os.WriteFile(output, []byte(svg), 0644); err != nil {
		panic(err)
	}
}
