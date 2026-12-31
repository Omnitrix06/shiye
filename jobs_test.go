package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestPartialBatchRetry(t *testing.T) {
	prevOutput, prevScans, prevJobs, prevTransport := output, scans, jobs, client.Transport
	defer func() { output, scans, jobs, client.Transport = prevOutput, prevScans, prevJobs, prevTransport }()
	output = t.TempDir()
	scans = []*Scan{examples()}
	jobs = nil
	var tries atomic.Int32
	client.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
		mt, content, status := "text/plain", "ok", 200
		switch r.URL.Path {
		case "/gallery":
			mt = "text/html; charset=UTF-8"
			content = `<a href="/one.txt">1</a><a href="/two.txt">2</a><a href="/three.txt">3</a>`
		case "/two.txt":
			if tries.Add(1) == 1 {
				status = 404
			}
		case "/one.txt", "/three.txt":
		default:
			return nil, fmt.Errorf("unknown test request")
		}
		return &http.Response{Request: r, StatusCode: status, Header: http.Header{"Content-Type": {mt}}, Body: io.NopCloser(strings.NewReader(content)), ContentLength: int64(len(content))}, nil
	})
	h := handler("127.0.0.1:1515")
	post := func(path string, params any, result any) {
		t.Helper()
		body, _ := json.Marshal(params)
		req := httptest.NewRequest("POST", "http://127.0.0.1:1515/api/"+path, bytes.NewReader(body))
		req.Header.Set("X-Shiye", "1")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), result) != nil {
			t.Fatalf("request %s: %s", path, w.Body.String())
		}
	}
	var scan Scan
	post("scan", map[string]any{"url": "https://example.org/gallery"}, &scan)
	if len(scan.Items) != 3 {
		t.Fatal(scan)
	}
	download := func(indices []int, pack bool) Report {
		var j Report
		post("download", map[string]any{"scan": scan.ID, "items": indices, "zip": pack}, &j)
		for range 500 {
			var reports []Report
			post("history", struct{}{}, &reports)
			if reports[0].ID == j.ID && reports[0].Status != "running" {
				return reports[0]
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("job timeout")
		return j
	}
	batch := download([]int{0, 1, 2}, true)
	if batch.Status != "done" || batch.Saved != 2 || len(batch.Errors) != 1 || batch.Errors[0].Index != 1 {
		t.Fatal(batch)
	}
	z, e := zip.OpenReader(filepath.Join(output, batch.Label))
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	if len(z.File) != 2 || z.File[0].Name != "one.txt" || z.File[1].Name != "three.txt" {
		t.Fatal(z.File)
	}
	retry := download([]int{batch.Errors[0].Index}, false)
	if retry.Status != "done" || retry.Label != "two.txt" || retry.Saved != 1 || tries.Load() != 2 {
		t.Fatal(retry)
	}
}

func TestCancelMidTransfer(t *testing.T) {
	for _, pack := range []bool{false, true} {
		t.Run(fmt.Sprintf("zip-%t", pack), func(t *testing.T) {
			j := newTestJob(t, pack)
			ctx, stop := context.WithCancel(context.Background())
			defer stop()
			before := client.Transport
			defer func() { client.Transport = before }()
			pr, pw := io.Pipe()
			defer pw.Close()
			client.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
				return &http.Response{Request: r, StatusCode: 200, Header: http.Header{"Content-Type": {"application/octet-stream"}}, Body: pr, ContentLength: -1}, nil
			})
			done := make(chan struct{})
			go func() {
				j.run(ctx, []Asset{{Name: "data.zip", Link: "https://example.org/data.zip"}}, []int{0})
				close(done)
			}()
			if _, err := pw.Write(make([]byte, 8192)); err != nil {
				t.Fatal(err)
			}
			stop()
			pw.Close()
			select {
			case <-done:
			case <-time.After(4 * time.Second):
				t.Fatal("cancel timeout")
			}
			list, _ := os.ReadDir(j.Dir)
			if j.Saved != 0 || j.Status != "cancelled" || len(list) > 0 {
				t.Error(j.Report, list)
			}
		})
	}
}

func TestZipCopyCancellation(t *testing.T) {
	ctx, stop := context.WithCancel(context.Background())
	stop()
	tmp := filepath.Join(t.TempDir(), "sample")
	if e := os.WriteFile(tmp, []byte("data"), 0600); e != nil {
		t.Fatal(e)
	}
	z := zip.NewWriter(io.Discard)
	defer z.Close()
	if e := addToZip(ctx, z, tmp, "sample"); e != context.Canceled {
		t.Errorf("zip copy returned %v", e)
	}
}

func TestRangePreview(t *testing.T) {
	before := client.Transport
	defer func() { client.Transport = before }()
	client.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("Range") != "bytes=6-9" {
			t.Errorf("range %s", r.Header.Get("Range"))
		}
		return &http.Response{Request: r, StatusCode: 206, Header: http.Header{"Content-Type": {"video/mp4"}, "Content-Range": {"bytes 6-9/20"}}, Body: io.NopCloser(strings.NewReader("abcd")), ContentLength: 4}, nil
	})
	req := httptest.NewRequest("GET", "http://127.0.0.1:1515/view/test/1", nil)
	req.Header.Set("Range", "bytes=6-9")
	w := httptest.NewRecorder()
	preview(w, req, Asset{Kind: "video", Name: "asset.mp4", Link: "https://example.org/asset.mp4"})
	if w.Code != 206 || w.Body.String() != "abcd" || w.Header().Get("Content-Range") != "bytes 6-9/20" {
		t.Fatal(w.Result())
	}
}
