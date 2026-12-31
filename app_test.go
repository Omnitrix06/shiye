package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestURL(t *testing.T) {
	for _, v := range []string{"", "ftp://test.example", "file:///x.html", "127.0.0.1", "https://[::1]:443", "http://[::ffff:127.0.0.2]", "http://192.168.0.1", "169.254.169.254", "https://x.local", "100.64.0.1", "localhost:8080", "http://user:pass@example.com", "https://example.com:25", "http://[fd00::1]", "https://x.test:70000"} {
		if _, e := parseSite(v); e == nil {
			t.Error("accepted", v)
		}
	}
	for _, v := range []string{" https://example.org/test?q=bc#tag ", "example.com", "//www.example.org/路径", "https://www.example.com:8443"} {
		u, e := parseSite(v)
		if e != nil || u.Scheme != "https" || u.Fragment != "" {
			t.Errorf("%s failed %v", v, e)
		}
	}
}
func TestParse(t *testing.T) {
	base, _ := url.Parse("https://www.example.com/index.html")
	html := `<html><head><title>风景 &amp; 资源</title><base href="https://cdn.example.com/b/"><link rel="stylesheet" href="site.css"><meta property="og:image" content="a.png#big"></head>
    <body><img src="a.png" srcset="a.png 1x, /2x.webp 2x" data-original="../lake" />
    <video poster="a.png"><source src="//media.example.com/v" type="video/mp4"></video>
    <a href="file?id=2" download="note.pdf">pdf</a><a href="other.htm">Not a file</a><a href="test.zip">ZIP</a>
    <audio src="s.ogg"></audio><script type="application/ld+json">{"contentUrl":"doc.pdf"}</script>
    <script src="bundle.js"></script><style>/*url(ignore.png)*/ @font-face{src:url('face.woff2')}</style>
    <div style="background:url(/image/banner.jpg#top)"></div><a href="?filename=list.csv">table</a>
    <img src="data:image/png,xyz"><img src="blob:https://example.org"><img src="http://127.0.0.1/private">
    </body></html>`
	s, css, e := parseHTML(base, strings.NewReader(html))
	if e != nil {
		t.Fatal(e)
	}
	if s.Title != "风景 & 资源" || len(css) != 1 || css[0] != "https://cdn.example.com/b/site.css" {
		t.Fatalf("%+v", s)
	}
	want := map[string]string{"site.css": "code", "a.png": "image", "2x.webp": "image", "lake": "image", "v": "video", "note.pdf": "doc", "test.zip": "archive", "s.ogg": "audio", "doc.pdf": "doc", "bundle.js": "code", "face.woff2": "font", "banner.jpg": "image", "list.csv": "doc"}
	for _, a := range s.Items {
		if want[a.Name] != a.Kind {
			t.Errorf("unexpected %+v", a)
		}
		if a.Name == "v" && (a.Link != "https://media.example.com/v" || a.Poster == 0 || s.Items[a.Poster-1].Name != "a.png") {
			t.Error(a)
		}
		if a.Name == "2x.webp" && a.Link != "https://cdn.example.com/2x.webp" {
			t.Error(a)
		}
		delete(want, a.Name)
	}
	if len(want) > 0 {
		t.Error("missing", want)
	}
}
func TestSafeNames(t *testing.T) {
	for _, raw := range []string{"../bad.svg", "..\\escape", "con.jpg", "nul", "c:foo.zip", "LPT1 ", ". ", "/", "bidi\u202egnp.exe"} {
		cleaned := fileName(raw, 1)
		if !filepath.IsLocal(cleaned) || filepath.Base(cleaned) != cleaned || strings.ContainsAny(cleaned, ":/\\\u202e") {
			t.Error(cleaned)
		}
	}
	if completeName("x.exe", "application/octet-stream") != "x.exe.download" {
		t.Error("unexpected executable suffix")
	}
	if completeName("download", "image/jpeg") != "download.jpg" {
		t.Error("no jpeg extension")
	}
}
func newTestJob(t *testing.T, z bool) *Job {
	_, stop := context.WithCancel(context.Background())
	return &Job{Report: Report{Status: "running", Label: "export.zip", Dir: t.TempDir(), Zip: z, Count: 3}, stop: stop}
}

const testPayload = "0123456789abcdef"

func testAssets(t *testing.T) []Asset {
	t.Helper()
	before := client.Transport
	t.Cleanup(func() { client.Transport = before })
	client.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
		w := httptest.NewRecorder()
		switch r.URL.Path {
		case "/photo.png", "/clip.mp4":
			http.ServeContent(w, r, r.URL.Path, time.Time{}, strings.NewReader(testPayload))
		default:
			http.NotFound(w, r)
		}
		return w.Result(), nil
	})
	return []Asset{
		{Name: "图片.png", Kind: "image", Link: "https://example.org/photo.png"},
		{Name: "clip.mp4", Kind: "video", Link: "https://example.org/clip.mp4"},
		{Name: "missing.doc", Kind: "doc", Link: "https://example.org/missing.doc"},
	}
}
func TestFiles(t *testing.T) {
	files := testAssets(t)
	assets := []Asset{files[0], files[2], files[0]}
	for _, pack := range []bool{true, false} {
		j := newTestJob(t, pack)
		j.run(context.Background(), assets, []int{0, 1, 2})
		if j.Saved != 2 || len(j.Errors) != 1 || j.Status != "done" {
			t.Fatalf("%+v", j.Report)
		}
		expected := []byte(testPayload)
		seen := map[string]bool{}
		if pack {
			z, e := zip.OpenReader(filepath.Join(j.Dir, j.Label))
			if e != nil {
				t.Fatal(e)
			}
			for _, item := range z.File {
				f, e := item.Open()
				if e != nil {
					t.Fatal(e)
				}
				data, e := io.ReadAll(f)
				f.Close()
				if e != nil || !bytes.Equal(data, expected) {
					t.Fatal("bad zip")
				}
				seen[item.Name] = true
			}
			z.Close()
		} else {
			entries, _ := os.ReadDir(j.Dir)
			for _, v := range entries {
				data, _ := os.ReadFile(filepath.Join(j.Dir, v.Name()))
				if !bytes.Equal(data, expected) {
					t.Error(v)
				}
				seen[v.Name()] = true
			}
		}
		if len(seen) != 2 || !seen["图片.png"] || !seen["图片 (2).png"] {
			t.Fatal(seen)
		}
	}
}
func TestCancel(t *testing.T) {
	assets := testAssets(t)
	ctx, stop := context.WithCancel(context.Background())
	stop()
	for _, pack := range []bool{true, false} {
		j := newTestJob(t, pack)
		j.run(ctx, assets, []int{0, 1})
		entries, _ := os.ReadDir(j.Dir)
		if len(entries) != 0 || j.Status != "cancelled" {
			t.Error(entries, j.Status)
		}
	}
}
func TestAPI(t *testing.T) {
	before := scans
	t.Cleanup(func() { scans = before })
	scans = []*Scan{{ID: "test", Items: testAssets(t)}}
	h := handler("127.0.0.1:1234")
	for _, q := range []struct {
		origin, header, route, body string
		code                        int
	}{
		{"https://example.com", "1", "init", "{}", 403}, {"", "", "init", "{}", 403},
		{"", "1", "init", "{}", 200}, {"", "1", "download", `{"scan":"invalid","items":[0]}`, 400},
		{"", "1", "download", `{"scan":"test","items":[-1]}`, 400},
		{"", "1", "download", `{"scan":"test","items":[0,0]}`, 400},
		{"", "1", "download", `{"scan":"demo","items":[0]}`, 400},
	} {
		r := httptest.NewRequest("POST", "http://127.0.0.1:1234/api/"+q.route, strings.NewReader(q.body))
		r.Header.Set("Origin", q.origin)
		r.Header.Set("X-Shiye", q.header)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != q.code {
			t.Error(w.Code, q)
		}
		if q.code == 200 {
			var state map[string]string
			if json.Unmarshal(w.Body.Bytes(), &state) != nil || len(state) != 1 || state["folder"] != output {
				t.Error("init must only include the output folder", w.Body.String())
			}
		}
	}
	for i, want := range map[string]int{"test/1": 206, "test/0": 206, "test/2": 415, "test/9999": 404, "demo/0": 404} {
		req := httptest.NewRequest("GET", "http://127.0.0.1:1234/view/"+i, nil)
		req.Header.Set("Range", "bytes=2-11")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != want || want == 206 && w.Body.Len() != 10 {
			t.Error(w.Code, i, w.Body.Len())
		}
	}
}

func TestScanHistory(t *testing.T) {
	before := scans
	t.Cleanup(func() { scans = before })
	scans = nil
	mockResponse(t, "text/html", `<img src="photo.png">`)
	h := handler("127.0.0.1:1234")
	var ids []string
	for range 17 {
		req := httptest.NewRequest("POST", "http://127.0.0.1:1234/api/scan", strings.NewReader(`{"url":"https://example.org/"}`))
		req.Header.Set("X-Shiye", "1")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		var s Scan
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &s) != nil || len(s.Items) != 1 || s.ID == "" {
			t.Fatal("invalid scan", w.Body.String())
		}
		ids = append(ids, s.ID)
	}
	if len(scans) != 15 || findScan(ids[0]) != nil || findScan(ids[1]) != nil || scans[0].ID != ids[2] || scans[14].ID != ids[16] {
		t.Fatal("scan history must retain only the most recent 15 pages")
	}
}

type transportFunc func(*http.Request) (*http.Response, error)

func (fn transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r) }
func TestStyleScanAndRedirect(t *testing.T) {
	before := client.Transport
	defer func() { client.Transport = before }()
	client.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
		code := 200
		header := http.Header{}
		content := ""
		switch r.URL.Path {
		case "", "/":
			header.Set("Content-Type", "text/html; charset=UTF-8")
			content = `<title>你好</title><link rel="stylesheet" href="css/lib.css">`
		case "/css/lib.css":
			header.Set("Content-Type", "text/css")
			content = `a{background:url(../art.jpg)} @font-face{src:url(font.woff2)}`
		case "/redir":
			code = 302
			header.Set("Location", "http://127.0.0.1/")
		case "/asset":
			header.Set("Content-Type", "image/png")
			content = "png"
		default:
			t.Errorf("unexpected request to %s", r.URL)
		}
		return &http.Response{Request: r, StatusCode: code, Header: header, Body: io.NopCloser(strings.NewReader(content)), ContentLength: int64(len(content))}, nil
	})
	ctx := context.Background()
	s, e := scanPage(ctx, "https://example.com", true)
	if e != nil || s.Title != "你好" || len(s.Items) != 3 || s.Items[1].Link != "https://example.com/art.jpg" || s.Items[2].Link != "https://example.com/css/font.woff2" {
		t.Fatal(s, e)
	}
	s, e = scanPage(ctx, "https://example.com/", false)
	if e != nil || len(s.Items) != 1 {
		t.Error(s, e)
	}
	if _, e = scanPage(ctx, "https://example.com/redir", true); e == nil {
		t.Error("accepted redirect")
	}
	s, e = scanPage(ctx, "https://example.com/asset", false)
	if e != nil || len(s.Items) != 1 || s.Items[0].Name != "asset.png" {
		t.Error(s, e)
	}
}
