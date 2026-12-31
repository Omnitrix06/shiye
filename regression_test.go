package main

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFallbackAndNames(t *testing.T) {
	page, _ := url.Parse("https://example.org/news/1")
	s, _, e := parseHTML(page, strings.NewReader(`<noscript><img src="/photo.jpg"></noscript>
 <a download="课程讲义" href="/notes.pdf">讲义</a>
 <link rel="ICON" href="/icon">
 <picture><source srcset="/large.webp 2x, /small.webp 1x"></picture>
 <script type="application/ld+json">{"image":"https:\/\/example.org\/cover.png?w=80\u0026h=40"}</script>
 <img src="https://EXAMPLE.org:443/large.webp#preview">
 <video poster="/photo.jpg"><source src="trailer.mp4"></video>`))
	if e != nil {
		t.Fatal(e)
	}
	want := map[string]string{"photo.jpg": "image", "课程讲义.pdf": "doc", "icon": "image", "large.webp": "image", "small.webp": "image", "cover.png": "image", "trailer.mp4": "video"}
	for _, a := range s.Items {
		if want[a.Name] != a.Kind {
			t.Errorf("unexpected resource %s (%s) %s", a.Name, a.Kind, a.Link)
		}
		if a.Name == "cover.png" && a.Link != "https://example.org/cover.png?w=80&h=40" {
			t.Errorf("JSON URL %q", a.Link)
		}
		delete(want, a.Name)
	}
	if len(want) != 0 {
		t.Error("missing resources", want)
	}
}
func TestNoscriptOnly(t *testing.T) {
	u, _ := url.Parse("https://example.org/")
	s, _, e := parseHTML(u, strings.NewReader(`<body><noscript><img src="no-js.jpg"></noscript></body>`))
	if e != nil || len(s.Items) != 1 || s.Items[0].Name != "no-js.jpg" {
		t.Error("missing noscript fallback", s, e)
	}
}
func mockResponse(t *testing.T, mt, payload string) {
	t.Helper()
	before := client.Transport
	t.Cleanup(func() { client.Transport = before })
	client.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{Request: r, StatusCode: 200, Header: http.Header{"Content-Type": []string{mt}}, Body: io.NopCloser(strings.NewReader(payload)), ContentLength: int64(len(payload))}, nil
	})
}
func TestRejectWrongMedia(t *testing.T) {
	for _, tc := range []struct{ mt, payload string }{
		{"application/json", `{"error":"expired"}`},
		{"text/plain", "Permission denied"},
		{"application/octet-stream", "<html>login required</html>"},
	} {
		t.Run(tc.mt, func(t *testing.T) {
			mockResponse(t, tc.mt, tc.payload)
			j := newTestJob(t, false)
			j.run(context.Background(), []Asset{{Name: "clip.mp4", Kind: "video", Link: "https://example.org/clip.mp4"}}, []int{0})
			list, _ := os.ReadDir(j.Dir)
			if j.Saved != 0 || j.Status != "failed" || len(list) > 0 {
				t.Errorf("saved error body: %+v", j.Report)
			}
		})
	}
}
func TestDirectFileNames(t *testing.T) {
	for _, name := range []string{"raw", "raw.bin", "clip.mp4"} {
		t.Run(name, func(t *testing.T) {
			mockResponse(t, "application/octet-stream", "\x00\x02\x01sample")
			s, e := scanPage(context.Background(), "https://example.org/"+name, false)
			if e != nil || len(s.Items) != 1 {
				t.Fatal(s, e)
			}
			j := newTestJob(t, false)
			j.Count = 1
			j.run(context.Background(), s.Items, []int{0})
			if _, err := os.Stat(filepath.Join(j.Dir, s.Items[0].Name)); err != nil {
				t.Errorf("preview %q, saved %q", s.Items[0].Name, j.Label)
			}
		})
	}
}
func TestQueryAndFragment(t *testing.T) {
	u, e := parseSite("example.org/path?a=素材 1&sig=x%2by#preview")
	if e != nil || u.RawQuery != "a=%E7%B4%A0%E6%9D%90%201&sig=x%2by" {
		t.Errorf("URL changed or not escaped: %v %v", u, e)
	}
}

func TestGBKPage(t *testing.T) {
	mockResponse(t, "text/html; charset=gbk", "<title>\xc4\xe3\xba\xc3</title><img src=\"/\xcd\xbc.png\">")
	scan, err := scanPage(context.Background(), "https://example.org/", false)
	if err != nil || scan.Title != "你好" || len(scan.Items) != 1 || scan.Items[0].Name != "图.png" {
		t.Fatal(scan, err)
	}
}
