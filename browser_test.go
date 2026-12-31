package main

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRenderedResources(t *testing.T) {
	w := &loginWindow{owner: "local-tab"}
	msg := browserEvent{Epoch: 5, Origin: "https://example.org", Payload: `{"items":[
 {"link":"https://EXAMPLE.org:443/first.jpg","kind":"image"},
 {"link":"https://example.org/first.jpg#preview","kind":"image"},
 {"link":"https://example.org/file","kind":"other","name":"课件.pdf"},
 {"link":"https://static.example.org/other.mp4","kind":"video","poster":"https://static.example.org/poster.png"},
 {"link":"http://example.org/pic.png","kind":"image"},
 {"link":"https://example.org:8443/download","kind":"audio"},
 {"link":"http://127.0.0.1/private.jpg","kind":"image"},
 {"link":"data:text/html,ignored","kind":"code"},
 {"link":"file:///example.jpg","kind":"image"}
 ]}`}
	scan := browserScan(msg, w)
	if scan == nil || !scan.Browser || len(scan.Items) != 6 {
		t.Fatal(scan)
	}
	for i, a := range scan.Items {
		if a.window != w || a.epoch != 5 || a.sameSite != (i < 2) {
			t.Errorf("bad origin for item %d: %s", i, a.Link)
		}
	}
	if scan.Items[1].Name != "课件.pdf" || scan.Items[1].Kind != "doc" || scan.Items[2].Poster != 4 {
		t.Fatal(scan.Items)
	}
	result, _ := json.Marshal(scan)
	if strings.Contains(string(result), w.owner) {
		t.Fatal("unexpected owner field in scan")
	}
	for _, origin := range []string{"http://127.0.0.1", "https://example.org/profile", "https://example.org/?secret=1", "file:///bad"} {
		msg.Origin = origin
		if browserScan(msg, w) != nil {
			t.Errorf("unexpected origin %v", origin)
		}
	}
}
func TestWindowOwnershipAndExpiry(t *testing.T) {
	before := activeWindow
	defer func() { activeWindow = before }()
	w := &loginWindow{owner: "local-tab", epoch: 4, ready: true}
	activeWindow = w
	w.latest = browserScan(browserEvent{Epoch: 4, Origin: "https://example.org", Payload: `{"items":[{"link":"https://example.org/one.pdf","kind":"doc"}]}`}, w)
	s := w.latest
	h := handler("127.0.0.1:5555")
	call := func(path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "http://127.0.0.1:5555/api/"+path, strings.NewReader(body))
		r.Header.Set("X-Shiye", "1")
		rw := httptest.NewRecorder()
		h.ServeHTTP(rw, r)
		return rw
	}
	if !strings.Contains(call("browser/status", `{"token":"local-tab"}`).Body.String(), "one.pdf") {
		t.Fatal("owner cannot see scan")
	}
	if strings.Contains(call("browser/status", `{"token":"other"}`).Body.String(), "one.pdf") {
		t.Fatal("scan visible in wrong tab")
	}
	if call("download", `{"items":[0],"scan":"`+s.ID+`"}`).Code != 400 {
		t.Fatal("wrong tab started task")
	}
	if findScan(s.ID) != s {
		t.Fatal("missing active scan")
	}
	w.epoch++
	w.latest = nil
	if findScan(s.ID) != nil {
		t.Fatal("stale scan")
	}
	if _, e := s.Items[0].open(context.Background(), ""); e != errPage {
		t.Fatalf("stale request: %v", e)
	}
}
