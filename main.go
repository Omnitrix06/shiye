package main

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed web
var web embed.FS

var mu sync.Mutex
var jobs []*Job
var scans []*Scan
var output string
var lastSeen atomic.Int64
var scanSlots = make(chan struct{}, 3)
var previewSlots = make(chan struct{}, 8)

func randomID() string { var b [16]byte; rand.Read(b[:]); return hex.EncodeToString(b[:]) }

func examples() *Scan {
	s := &Scan{ID: "demo", Title: "示例资源"}
	for _, row := range [][4]string{
		{"coast.png", "海岸公路.png", "image", "790 × 492"},
		{"day.mp4", "海岛日记.mp4", "video", "00:12"},
		{"summer.jpg", "夏日山居.jpg", "image", "790 × 492"},
		{"surf.mp3", "海浪轻响.mp3", "audio", "00:06"},
		{"moon.webp", "星月湖畔.webp", "image", "790 × 492"},
		{"guide.txt", "海边旅行清单.txt", "doc", ""},
		{"landscape.zip", "风景壁纸合集.zip", "archive", ""},
		{"digits.ttf", "PixelDigits.ttf", "font", ""},
		{"sea.css", "海岸配色.css", "code", ""},
		{"sunset.png", "橘色日落.png", "image", "790 × 492"},
		{"sky.json", "天空色卡.json", "other", ""},
		{"sun.csv", "日照记录示例.csv", "doc", ""},
	} {
		st, e := fs.Stat(web, "web/sample/"+row[0])
		if e != nil {
			panic(e)
		}
		a := Asset{sample: row[0], Name: row[1], Kind: row[2], Size: st.Size(), Info: row[3]}
		if a.Kind == "video" {
			a.Poster = 10
		}
		s.Items = append(s.Items, a)
	}
	return s
}
func findScan(id string) *Scan {
	mu.Lock()
	defer mu.Unlock()
	if activeWindow != nil && activeWindow.latest != nil && activeWindow.latest.ID == id {
		return activeWindow.latest
	}
	for _, s := range scans {
		if s.ID == id {
			return s
		}
	}
	return nil
}
func findJob(id string) *Job {
	for _, j := range jobs {
		if j.ID == id {
			return j
		}
	}
	return nil
}
func send(w http.ResponseWriter, data any, e error) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if e != nil {
		w.WriteHeader(http.StatusBadRequest)
		data = map[string]string{"error": e.Error()}
	}
	json.NewEncoder(w).Encode(data)
}

func api(w http.ResponseWriter, r *http.Request) {
	var in struct {
		URL, Scan, ID, Token string
		Items                []int
		Zip, Styles          bool
	}
	if e := json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536)).Decode(&in); e != nil {
		send(w, nil, errors.New("请求无效"))
		return
	}
	if strings.HasPrefix(r.URL.Path, "/api/browser/") {
		browserAPI(w, r, in.Token, in.URL, in.Scan)
		return
	}
	switch r.URL.Path {
	case "/api/init":
		send(w, map[string]any{"demo": findScan("demo"), "folder": output}, nil)
	case "/api/ping":
		send(w, true, nil)
	case "/api/scan":
		select {
		case scanSlots <- struct{}{}:
			defer func() { <-scanSlots }()
		default:
			send(w, nil, errors.New("正在解析其他网页，请稍后再试"))
			return
		}
		s, e := scanPage(r.Context(), in.URL, in.Styles)
		if e == nil {
			mu.Lock()
			if len(scans) >= 16 {
				scans = append(scans[:1], scans[2:]...)
			}
			scans = append(scans, s)
			mu.Unlock()
		}
		send(w, s, e)
	case "/api/download":
		s := findScan(in.Scan)
		if s == nil {
			send(w, nil, errors.New("解析结果已过期，请重新解析"))
			return
		}
		if s.Browser && (len(s.Items) == 0 || s.Items[0].window.owner != in.Token) {
			send(w, nil, errors.New("请从启动该浏览器的拾页标签页下载"))
			return
		}
		j, e := startJob(s, in.Items, in.Zip)
		send(w, j, e)
	case "/api/history":
		mu.Lock()
		list := make([]Report, 0, len(jobs))
		for _, j := range jobs {
			if j.owner != "" && j.owner != in.Token {
				continue
			}
			list = append(list, j.Report)
		}
		mu.Unlock()
		send(w, list, nil)
	case "/api/cancel":
		mu.Lock()
		if j := findJob(in.ID); j != nil {
			j.stop()
		}
		mu.Unlock()
		send(w, true, nil)
	case "/api/folder":
		dir := output
		mu.Lock()
		if j := findJob(in.ID); j != nil {
			dir = j.Dir
		}
		mu.Unlock()
		if e := os.MkdirAll(dir, 0755); e != nil {
			send(w, nil, errors.New("无法访问下载文件夹"))
			return
		}
		send(w, true, openLocal(dir))
	default:
		http.NotFound(w, r)
	}
}
func handler(addr string) http.Handler {
	sub, _ := fs.Sub(web, "web")
	static := http.FileServer(http.FS(sub))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; connect-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; object-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		if r.Host != addr || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "http://"+addr) {
			http.Error(w, "forbidden", 403)
			return
		}
		path := r.URL.Path
		if strings.HasPrefix(path, "/api/") {
			if r.Method != "POST" || r.Header.Get("X-Shiye") != "1" {
				http.Error(w, "forbidden", 403)
				return
			}
			lastSeen.Store(time.Now().Unix())
			api(w, r)
			return
		}
		if r.Method != "GET" && r.Method != "HEAD" {
			http.Error(w, "method", 405)
			return
		}
		if strings.HasPrefix(path, "/view/") {
			parts := strings.Split(path, "/")
			if len(parts) == 4 {
				s := findScan(parts[2])
				i, e := strconv.Atoi(parts[3])
				if s != nil && e == nil && i >= 0 && i < len(s.Items) {
					select {
					case previewSlots <- struct{}{}:
						defer func() { <-previewSlots }()
					case <-r.Context().Done():
						return
					}
					preview(w, r, s.Items[i])
					return
				}
			}
			http.NotFound(w, r)
			return
		}
		switch path {
		case "/", "/app.js", "/style.css", "/cloud.svg", "/coast.png", "/licenses.txt":
			if path == "/coast.png" {
				w.Header().Set("Cache-Control", "private, max-age=3600")
			}
			static.ServeHTTP(w, r)
		default:
			http.NotFound(w, r)
		}
	})
}

func main() {
	port := flag.Int("port", 17832, "local port (0 for automatic)")
	silent := flag.Bool("no-open", false, "do not launch browser")
	folder := flag.String("folder", "", "use another download directory")
	flag.Parse()
	output = filepath.Join(downloadsDir(), "拾页下载")
	if *folder != "" {
		p, e := filepath.Abs(*folder)
		if e != nil {
			panic(e)
		}
		output = p
	}
	scans = []*Scan{examples()}
	ln, e := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", *port))
	if e != nil && *port == 17832 {
		ln, e = net.Listen("tcp4", "127.0.0.1:0")
	}
	if e != nil {
		panic(e)
	}
	host := ln.Addr().String()
	server := http.Server{Handler: handler(host), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, IdleTimeout: 75 * time.Second, MaxHeaderBytes: 1 << 17}
	lastSeen.Store(time.Now().Unix())
	fmt.Println("http://" + host + "/")
	if !*silent {
		go func() {
			if e := openLocal("http://" + host + "/"); e != nil {
				showURL("http://" + host + "/")
			}
			for range time.Tick(time.Minute) {
				if time.Now().Unix()-lastSeen.Load() < 300 {
					continue
				}
				mu.Lock()
				idle := activeWindow == nil
				for _, j := range jobs {
					if j.Status == "running" {
						idle = false
						break
					}
				}
				mu.Unlock()
				if idle {
					server.Close()
					return
				}
			}
		}()
	}
	if e := server.Serve(ln); e != nil && e != http.ErrServerClosed {
		panic(e)
	}
}
