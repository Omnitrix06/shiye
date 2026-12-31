package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"
)

type Asset struct {
	Name        string `json:"name"`
	Kind        string `json:"kind"`
	Link        string `json:"url"`
	Size        int64  `json:"size,omitempty"`
	Poster      int    `json:"poster,omitempty"` // one-based
	Info        string `json:"info,omitempty"`
	ref, sample string
	window      *loginWindow
	epoch       int
	sameSite    bool
}
type Scan struct {
	ID      string  `json:"id"`
	Page    string  `json:"page"`
	Title   string  `json:"title"`
	Items   []Asset `json:"items"`
	Note    string  `json:"note,omitempty"`
	Browser bool    `json:"browser,omitempty"`
	seen    map[string]int
}

var formats = map[string]string{}
var groups = map[string]string{
	"image":   "jpg jpeg webp png gif bmp apng avif tif tiff ico svg heic heif jxl jfif",
	"video":   "mp4 mov webm ogv avi mkv m4v flv wmv mpg mpeg 3gp",
	"audio":   "mp3 wav aac m4a flac opus oga ogg wma aiff mid midi",
	"doc":     "pdf doc docx xls xlsx csv tsv ppt pptx epub txt md rtf odt ods odp mobi srt vtt",
	"font":    "woff woff2 ttf otf eot",
	"archive": "zip rar 7z gz tgz tar bz2 xz zst",
	"code":    "js mjs cjs css scss jsx tsx map wasm",
	"other":   "json xml webmanifest yaml yml glb gltf obj stl psd ai eps sketch fig m3u8 mpd",
}

func init() {
	for k, v := range groups {
		for _, ext := range strings.Fields(v) {
			formats[ext] = k
		}
	}
}
func extension(name string) string { return strings.ToLower(strings.TrimPrefix(path.Ext(name), ".")) }
func kindByType(mt string) string {
	mt = strings.ToLower(strings.TrimSpace(strings.Split(mt, ";")[0]))
	prefix, _, _ := strings.Cut(mt, "/")
	switch prefix {
	case "image", "audio", "video", "font":
		return prefix
	}
	switch mt {
	case "application/pdf", "text/csv", "text/plain":
		return "doc"
	case "text/css", "text/javascript", "application/javascript", "application/wasm":
		return "code"
	case "application/zip", "application/x-7z-compressed", "application/x-rar-compressed":
		return "archive"
	}
	return ""
}

func fileName(raw string, idx int) string {
	name := strings.Map(func(c rune) rune {
		if unicode.IsControl(c) || unicode.In(c, unicode.Cf) || strings.ContainsRune("<>:\"/\\|?*", c) {
			return '_'
		}
		return c
	}, raw)
	name = strings.Trim(name, " .")
	if name == "" {
		name = fmt.Sprintf("resource-%03d", idx)
	}
	ext := path.Ext(name)
	if len(ext) > 16 {
		ext = ""
	}
	stem := []rune(strings.TrimSuffix(name, ext))
	if len(stem) > 86 {
		stem = stem[:86]
	}
	name = string(stem) + ext
	head, _, _ := strings.Cut(name, ".")
	if reserved.MatchString(strings.TrimSpace(head)) {
		name = "_" + name
	}
	return name
}

var reserved = regexp.MustCompile("(?i)^(con|prn|aux|nul|conin\\$|conout\\$|com[0-9¹²³]|lpt[0-9¹²³])$")
var cssLink = regexp.MustCompile(`(?is)url\(\s*(?:"([^"]*)"|'([^']*)'|([^)'"]+))\s*\)|@import\s*["']([^"']+)["']`)
var cssComment = regexp.MustCompile(`(?s)/\*.*?\*/`)
var mediaKeys = regexp.MustCompile(`(?i)"(?:image|imageUrl|thumbnailUrl|contentUrl|audio|video|src|poster|downloadUrl)"\s*:\s*("(?:[^"\\]|\\.)+")`)

const limitItems = 1500

func resolve(base *url.URL, s string) *url.URL {
	s = strings.TrimSpace(s)
	if len(s) == 0 || len(s) > 8192 || s[0] == '#' || strings.HasPrefix(s, "data:") {
		return nil
	}
	u, e := base.Parse(s)
	if e != nil || !valid(u) {
		return nil
	}
	cleanURL(u)
	return u
}

// Duplicate references, including fragments on the same URL, share one asset.
func (s *Scan) add(base *url.URL, raw, hint, proposed string) int {
	u := resolve(base, raw)
	if u == nil {
		return -1
	}
	link := u.String()
	key := identity(*u)
	if i, ok := s.seen[key]; ok {
		return i
	}
	if len(s.Items) >= limitItems {
		s.Note = "已保留前 1500 个资源。"
		return -1
	}
	name := path.Base(u.Path)
	if name == "." || name == "/" || strings.HasSuffix(u.Path, "/") {
		name = ""
	}
	if proposed != "" {
		suggested := path.Base(proposed)
		if extension(suggested) == "" && formats[extension(name)] != "" {
			suggested += path.Ext(name)
		}
		name = suggested
	}
	kind := formats[extension(name)]
	if kind == "" {
		q := u.Query()
		for _, key := range []string{"filename", "file", "name", "download", "format", "fm", "type"} {
			value := q.Get(key)
			if k := formats[extension(value)]; k != "" {
				kind = k
				name = path.Base(value)
				break
			} else if k := formats[strings.ToLower(value)]; k != "" {
				kind = k
				name += "." + strings.ToLower(value)
				break
			}
		}
	}
	if kind == "" {
		kind = hint
	}
	if kind == "" {
		return -1
	}
	i := len(s.Items)
	s.seen[key] = i
	s.Items = append(s.Items, Asset{Name: fileName(name, i+1), Kind: kind, Link: link, ref: base.String()})
	return i
}

func (s *Scan) css(base *url.URL, body string) {
	for _, m := range cssLink.FindAllStringSubmatch(cssComment.ReplaceAllString(body, ""), limitItems) {
		k := "image"
		if m[4] != "" || strings.HasPrefix(strings.ToLower(m[0]), "@import") {
			k = "code"
		}
		s.add(base, m[1]+m[2]+m[3]+m[4], k, "")
	}
}
func (s *Scan) srcset(base *url.URL, raw string) {
	// A URL may itself contain commas, including inside an inline data URI.
	for len(raw) > 0 {
		raw = strings.TrimLeft(raw, ", \t\n\r\f")
		if raw == "" {
			break
		}
		end := strings.IndexAny(raw, " \t\n\r\f")
		if end < 0 {
			end = len(raw)
		}
		item := raw[:end]
		raw = raw[end:]
		s.add(base, strings.TrimRight(item, ","), "image", "")
		if !strings.HasSuffix(item, ",") {
			_, raw, _ = strings.Cut(raw, ",")
		}
	}
}
func newScan(u *url.URL) *Scan {
	return &Scan{ID: randomID(), Page: u.String(), Title: u.Hostname(), Items: []Asset{}, seen: map[string]int{}}
}
func parseHTML(page *url.URL, r io.Reader) (*Scan, []string, error) {
	doc, e := html.ParseWithOptions(r, html.ParseOptionEnableScripting(false))
	if e != nil {
		return nil, nil, errors.New("无法读取网页内容")
	}
	s := newScan(page)
	base := page
	for n := range doc.Descendants() {
		if n.Type == html.ElementNode && n.Data == "base" {
			for _, a := range n.Attr {
				if a.Key == "href" {
					if u := resolve(page, a.Val); u != nil {
						base = u
					}
				}
			}
			break
		}
	}
	var sheets []string
	for n := range doc.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		a := map[string]string{}
		for _, v := range n.Attr {
			a[v.Key] = v.Val
		}
		add := func(raw, kind string) int { return s.add(base, raw, kind, "") }
		sources := func(kind string) int {
			first := -1
			for _, key := range []string{"src", "data-src", "data-original", "data-lazy-src", "data-lazy", "data-url", "data-actualsrc", "data-original-src", "data-echo", "data-thumb", "data-zoom-image", "data-full", "data-high-res-src"} {
				if id := add(a[key], kind); first < 0 && id >= 0 {
					first = id
				}
			}
			return first
		}
		switch n.Data {
		case "title":
			if n.FirstChild != nil && n.Parent != nil && n.Parent.Data == "head" {
				label := strings.Join(strings.Fields(n.FirstChild.Data), " ")
				if label != "" {
					s.Title = string([]rune(label)[:min(140, len([]rune(label)))])
				}
			}
		case "img", "picture":
			sources("image")
		case "image":
			add(a["href"], "image")
		case "input":
			if a["type"] == "image" {
				sources("image")
			}
		case "video", "audio", "source":
			k := n.Data
			if k == "source" {
				k = kindByType(a["type"])
				if k == "" {
					k = "image"
					if n.Parent != nil && (n.Parent.Data == "audio" || n.Parent.Data == "video") {
						k = n.Parent.Data
					}
				}
			}
			i := sources(k)
			poster := a["poster"]
			if n.Data == "source" && n.Parent != nil {
				for _, v := range n.Parent.Attr {
					if v.Key == "poster" {
						poster = v.Val
					}
				}
			}
			p := add(poster, "image")
			if i >= 0 && p >= 0 {
				s.Items[i].Poster = p + 1
			}
		case "track":
			add(a["src"], "doc")
		case "a", "area":
			k := kindByType(a["type"])
			if _, ok := a["download"]; ok && k == "" {
				k = "other"
			}
			s.add(base, a["href"], k, a["download"])
		case "object":
			add(a["data"], "other")
		case "embed":
			add(a["src"], "other")
		case "iframe":
			add(a["src"], "")
		case "script":
			add(a["src"], "code")
			if strings.Contains(a["type"], "json") && n.FirstChild != nil {
				for _, m := range mediaKeys.FindAllStringSubmatch(n.FirstChild.Data, limitItems) {
					var link string
					if len(m[1]) <= 49154 && json.Unmarshal([]byte(m[1]), &link) == nil {
						add(link, "")
					}
				}
			}
		case "link":
			rel := strings.Fields(strings.ToLower(a["rel"]))
			k := ""
			switch {
			case slices.Contains(rel, "stylesheet"):
				k = "code"
			case slices.Contains(rel, "icon") || slices.Contains(rel, "apple-touch-icon") || slices.Contains(rel, "apple-touch-icon-precomposed") || slices.Contains(rel, "mask-icon"):
				k = "image"
			case slices.Contains(rel, "modulepreload"):
				k = "code"
			case slices.Contains(rel, "preload") || slices.Contains(rel, "prefetch"):
				k = map[string]string{"image": "image", "audio": "audio", "video": "video", "script": "code", "style": "code", "font": "font"}[a["as"]]
			case slices.Contains(rel, "manifest"):
				k = "other"
			default:
				continue
			}
			i := add(a["href"], k)
			if i >= 0 && (slices.Contains(rel, "stylesheet") || a["as"] == "style") && len(sheets) < 8 && !slices.Contains(sheets, s.Items[i].Link) {
				sheets = append(sheets, s.Items[i].Link)
			}
		case "meta":
			tag := strings.ToLower(a["property"] + a["name"])
			switch tag {
			case "og:image", "og:image:url", "og:image:secure_url", "twitter:image", "twitter:image:src", "msapplication-tileimage":
				add(a["content"], "image")
			case "og:audio", "og:audio:url", "og:audio:secure_url":
				add(a["content"], "audio")
			case "og:video", "og:video:url", "og:video:secure_url":
				add(a["content"], "video")
			}
		case "style":
			if n.FirstChild != nil {
				s.css(base, n.FirstChild.Data)
			}
		}
		for _, key := range []string{"srcset", "data-srcset", "data-lazy-srcset", "imagesrcset"} {
			if a[key] != "" {
				s.srcset(base, a[key])
			}
		}
		for _, key := range []string{"background", "data-bg", "data-background", "data-background-image", "data-bg-src"} {
			val := a[key]
			if strings.Contains(strings.ToLower(val), "url(") {
				s.css(base, val)
			} else {
				add(val, "image")
			}
		}
		if a["style"] != "" {
			s.css(base, a["style"])
		}
	}
	for i := range s.Items {
		s.Items[i].ref = page.String()
	}
	return s, sheets, nil
}
func (s *Scan) includeStyles(ctx context.Context, links []string) {
	if len(links) == 0 {
		return
	}
	ctx, stop := context.WithTimeout(ctx, 6*time.Second)
	defer stop()
	type sheet struct {
		base *url.URL
		css  string
	}
	found := make([]sheet, len(links))
	var wg sync.WaitGroup
	for i, link := range links {
		wg.Go(func() {
			r, e := fetch(ctx, link, s.Page, "")
			if e != nil {
				return
			}
			defer r.Body.Close()
			if strings.Contains(r.Header.Get("Content-Type"), "html") {
				return
			}
			b, e := readLimited(r.Body, 2<<20)
			if e == nil {
				found[i] = sheet{r.Request.URL, string(b)}
			}
		})
	}
	wg.Wait()
	skipped := 0
	for _, v := range found {
		if v.base != nil {
			s.css(v.base, v.css)
		} else {
			skipped++
		}
	}
	if skipped > 0 {
		s.Note += fmt.Sprintf("有 %d 个外部样式表未能读取，部分背景图或字体可能缺失。", skipped)
	}
}

func scanPage(ctx context.Context, raw string, styles bool) (*Scan, error) {
	u, e := parseSite(raw)
	if e != nil {
		return nil, e
	}
	ctx, stop := context.WithTimeout(ctx, 32*time.Second)
	defer stop()
	resp, e := fetch(ctx, u.String(), "", "")
	if e != nil {
		return nil, e
	}
	defer resp.Body.Close()
	page := resp.Request.URL
	ct := resp.Header.Get("Content-Type")
	mt, _, _ := mime.ParseMediaType(ct)
	cd, params, _ := mime.ParseMediaType(resp.Header.Get("Content-Disposition"))
	if cd == "attachment" || (mt != "" && mt != "text/html" && mt != "application/xhtml+xml") {
		s := newScan(page)
		k := kindByType(mt)
		if k == "" {
			k = "other"
		}
		idx := s.add(page, page.String(), k, params["filename"])
		if idx < 0 {
			return nil, errAddress
		}
		s.Items[idx].Size = max(0, resp.ContentLength)
		s.Items[idx].Name = completeName(s.Items[idx].Name, mt)
		if mt == "text/css" {
			if data, e := readLimited(resp.Body, 2<<20); e == nil {
				s.css(page, string(data))
			}
		}
		return s, nil
	}
	body, e := readLimited(resp.Body, 8<<20)
	if e != nil {
		return nil, e
	}
	reader, e := charset.NewReader(bytes.NewReader(body), ct)
	if e != nil {
		return nil, errors.New("无法识别网页编码")
	}
	s, links, e := parseHTML(page, reader)
	if e != nil {
		return nil, e
	}
	if styles {
		s.includeStyles(ctx, links)
	}
	return s, nil
}
