package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Problem struct {
	Name  string `json:"name"`
	Error string `json:"error"`
	Index int    `json:"index"`
}
type Report struct {
	ID      string    `json:"id"`
	Label   string    `json:"label"`
	Dir     string    `json:"dir"`
	When    int64     `json:"when"`
	Status  string    `json:"status"`
	Count   int       `json:"count"`
	Saved   int       `json:"saved"`
	Bytes   int64     `json:"bytes"`
	Current string    `json:"current"`
	Errors  []Problem `json:"errors"`
	Zip     bool      `json:"zip"`
	ScanID  string    `json:"scan"`
}
type Job struct {
	Report
	stop  context.CancelFunc
	owner string
}

func completeName(name, mt string) string {
	ext := extension(name)
	if formats[ext] != "" || ext == "download" {
		return name
	}
	mt = strings.ToLower(strings.TrimSpace(strings.Split(mt, ";")[0]))
	extra := map[string]string{"image/jpeg": "jpg", "image/svg+xml": "svg", "audio/mpeg": "mp3", "video/quicktime": "mov", "text/plain": "txt", "text/javascript": "js", "application/javascript": "js", "image/x-icon": "ico", "audio/x-wav": "wav"}[mt]
	if extra == "" {
		exts, _ := mime.ExtensionsByType(mt)
		for _, v := range exts {
			if formats[strings.TrimPrefix(v, ".")] != "" {
				extra = strings.TrimPrefix(v, ".")
				break
			}
		}
	}
	if extra != "" {
		return name + "." + extra
	}
	return name + ".download"
}

func (a Asset) open(ctx context.Context, br string) (*http.Response, error) {
	if a.window != nil {
		return a.openFromWindow(ctx, br)
	}
	if a.sample == "" {
		return fetch(ctx, a.Link, a.ref, br)
	}
	f, e := web.Open("web/sample/" + a.sample)
	if e != nil {
		return nil, e
	}
	return &http.Response{Body: f, ContentLength: a.Size, StatusCode: 200, Header: http.Header{"Content-Type": []string{mime.TypeByExtension(filepath.Ext(a.sample))}}}, nil
}

func uniqueName(name string, n int) string {
	if n == 1 {
		return name
	}
	ext := filepath.Ext(name)
	return fmt.Sprintf("%s (%d)%s", strings.TrimSuffix(name, ext), n, ext)
}
func publish(temp, dir, name string) (string, error) {
	// The data is complete before it ever becomes visible with its final name.
	markInternet(temp)
	for i := 1; i < 10000; i++ {
		final := filepath.Join(dir, uniqueName(name, i))
		e := moveNew(temp, final)
		if e == nil {
			return filepath.Base(final), nil
		}
		if !os.IsExist(e) && !errors.Is(e, os.ErrExist) {
			return "", e
		}
	}
	return "", errors.New("同名文件过多")
}

type progressWriter struct{ job *Job }

func (p progressWriter) Write(b []byte) (int, error) {
	mu.Lock()
	p.job.Bytes += int64(len(b))
	mu.Unlock()
	return len(b), nil
}

func (j *Job) saveOne(ctx context.Context, a Asset, dir string) (string, string, error) {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Minute)
	defer cancel()
	r, e := a.open(ctx, "")
	if e != nil {
		return "", "", e
	}
	defer r.Body.Close()
	mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if mt == "text/html" || mt == "application/xhtml+xml" {
		return "", "", errors.New("站点返回了网页，可能需要登录")
	}
	if r.ContentLength > 4<<30 {
		return "", "", errors.New("单个文件超过 4 GB")
	}
	reader := bufio.NewReader(r.Body)
	first, _ := reader.Peek(512)
	if len(first) == 0 {
		return "", "", errors.New("站点返回空文件")
	}
	detected := http.DetectContentType(first)
	if strings.HasPrefix(detected, "text/html") {
		return "", "", errors.New("返回了 HTML 页面")
	}
	if a.Kind == "image" || a.Kind == "video" || a.Kind == "audio" {
		textual := strings.HasPrefix(detected, "text/") || strings.HasPrefix(detected, "application/xml")
		svg := a.Kind == "image" && (mt == "image/svg+xml" || extension(a.Name) == "svg")
		if !svg && textual && (strings.HasPrefix(mt, "text/") || mt == "application/json" || strings.HasSuffix(mt, "+json") || mt == "application/xml" || mt == "application/octet-stream" || mt == "") {
			return "", "", errors.New("站点返回了文字或错误信息，未保存为媒体文件")
		}
	}
	if mt == "" || mt == "application/octet-stream" {
		mt = detected
	}
	name := a.Name
	if _, m, e := mime.ParseMediaType(r.Header.Get("Content-Disposition")); e == nil && m["filename"] != "" {
		name = fileName(m["filename"], 1)
	}
	name = completeName(name, mt)
	f, e := os.CreateTemp(dir, ".shiye-*.part")
	if e != nil {
		return "", "", errors.New("无法写入下载目录")
	}
	temp := f.Name()
	n, e := io.Copy(io.MultiWriter(f, progressWriter{j}), io.LimitReader(reader, (4<<30)+1))
	closeErr := f.Close()
	if e != nil || closeErr != nil || n > 4<<30 || ctx.Err() != nil || (r.ContentLength > 0 && n != r.ContentLength) {
		os.Remove(temp)
		if n > 4<<30 {
			return "", "", errors.New("单个文件超过 4 GB")
		}
		return "", "", errors.New("传输中断或磁盘空间不足")
	}
	return temp, name, nil
}

type cancelReader struct {
	ctx context.Context
	src io.Reader
}

func (r cancelReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.src.Read(p)
}

func addToZip(ctx context.Context, z *zip.Writer, temp, name string) error {
	f, e := os.Open(temp)
	if e != nil {
		return e
	}
	defer f.Close()
	h := &zip.FileHeader{Name: name, Method: zip.Store, Modified: time.Now()}
	out, e := z.CreateHeader(h)
	if e != nil {
		return e
	}
	_, e = io.Copy(out, cancelReader{ctx, f})
	return e
}

func (j *Job) run(ctx context.Context, assets []Asset, indices []int) {
	defer j.stop()
	status := "done"
	defer func() { mu.Lock(); j.Status = status; j.Current = ""; mu.Unlock() }()
	fail := func(i int, name, reason string) {
		mu.Lock()
		j.Errors = append(j.Errors, Problem{name, reason, i})
		mu.Unlock()
	}
	dir := j.Dir
	if e := os.MkdirAll(dir, 0755); e != nil {
		fail(-1, j.Label, "无法创建下载目录")
		status = "failed"
		return
	}
	var archive *os.File
	var zw *zip.Writer
	used := map[string]bool{}
	if j.Zip {
		var e error
		archive, e = os.CreateTemp(dir, ".shiye-*.part")
		if e != nil {
			status = "failed"
			fail(-1, j.Label, "无法创建压缩包")
			return
		}
		defer os.Remove(archive.Name())
		zw = zip.NewWriter(archive)
	}
	for _, i := range indices {
		if ctx.Err() != nil {
			status = "cancelled"
			break
		}
		a := assets[i]
		mu.Lock()
		j.Current = a.Name
		mu.Unlock()
		temp, name, e := j.saveOne(ctx, a, dir)
		if e != nil {
			if ctx.Err() != nil {
				status = "cancelled"
				break
			}
			fail(i, a.Name, e.Error())
			continue
		}
		if ctx.Err() != nil {
			os.Remove(temp)
			status = "cancelled"
			break
		}
		if j.Zip {
			for n := 1; ; n++ {
				candidate := uniqueName(name, n)
				key := strings.ToLower(candidate)
				if !used[key] {
					name = candidate
					used[key] = true
					break
				}
			}
			e = addToZip(ctx, zw, temp, name)
			os.Remove(temp)
			if ctx.Err() != nil {
				status = "cancelled"
				break
			}
			if e != nil {
				fail(i, a.Name, "无法写入压缩包")
				status = "failed"
				break
			}
		} else {
			name, e = publish(temp, dir, name)
			if e != nil {
				os.Remove(temp)
				fail(i, a.Name, "保存失败，请检查文件名或磁盘空间")
				continue
			}
		}
		mu.Lock()
		j.Saved++
		if !j.Zip && j.Count == 1 {
			j.Label = name
		}
		mu.Unlock()
	}
	if j.Zip {
		e1 := zw.Close()
		e2 := archive.Close()
		if ctx.Err() != nil {
			status = "cancelled"
		} else if e1 != nil || e2 != nil {
			status = "failed"
			fail(-1, j.Label, "压缩包写入失败")
		}
		if status == "done" && j.Saved > 0 {
			name, e := publish(archive.Name(), dir, j.Label)
			if e != nil {
				status = "failed"
				fail(-1, j.Label, "压缩包保存失败")
			} else {
				mu.Lock()
				j.Label = name
				mu.Unlock()
			}
		}
		if status != "done" {
			mu.Lock()
			j.Saved = 0
			mu.Unlock()
		}
	}
	if status == "done" && j.Saved == 0 {
		status = "failed"
	}
}

func startJob(s *Scan, ids []int, pack bool) (Report, error) {
	if len(ids) < 1 || len(ids) > len(s.Items) {
		return Report{}, errors.New("请勾选需要下载的文件")
	}
	seen := map[int]bool{}
	for _, i := range ids {
		if i < 0 || i >= len(s.Items) || seen[i] {
			return Report{}, errors.New("选择的资源无效")
		}
		seen[i] = true
	}
	mu.Lock()
	defer mu.Unlock()
	active := 0
	for _, j := range jobs {
		if j.Status == "running" {
			active++
		}
	}
	if active >= 3 {
		return Report{}, errors.New("已有 3 个任务在运行，请稍后再试")
	}
	label := "拾页示例"
	if u, e := url.Parse(s.Page); e == nil && u.Hostname() != "" {
		label = fileName(u.Hostname(), 1)
	}
	id := randomID()
	label += "-" + time.Now().Format("0102-150405") + "-" + id[:4]
	dir := output
	if pack {
		label += ".zip"
	} else if len(ids) > 1 {
		dir = filepath.Join(output, label)
	} else {
		label = s.Items[ids[0]].Name
	}
	ctx, cancel := context.WithCancel(context.Background())
	j := &Job{Report: Report{ID: id, Label: label, Dir: dir, When: time.Now().UnixMilli(), Status: "running", Count: len(ids), ScanID: s.ID, Zip: pack, Errors: []Problem{}}, stop: cancel}
	if s.Browser {
		j.owner = s.Items[0].window.owner
	}
	jobs = append([]*Job{j}, jobs...)
	if len(jobs) > 50 {
		for i := len(jobs) - 1; i >= 0; i-- {
			if jobs[i].Status != "running" {
				jobs = append(jobs[:i], jobs[i+1:]...)
				break
			}
		}
	}
	go j.run(ctx, s.Items, ids)
	return j.Report, nil
}

// Only media can be displayed inline. Documents and scripts are never served as active content.
func preview(w http.ResponseWriter, r *http.Request, a Asset) {
	if a.Kind != "image" && a.Kind != "video" && a.Kind != "audio" {
		http.Error(w, "unsupported", 415)
		return
	}
	if a.sample != "" {
		b, _ := web.ReadFile("web/sample/" + a.sample)
		http.ServeContent(w, r, a.sample, time.Time{}, bytes.NewReader(b))
		return
	}
	ctx, stop := context.WithTimeout(r.Context(), 5*time.Minute)
	defer stop()
	resp, e := a.open(ctx, r.Header.Get("Range"))
	if e != nil {
		http.Error(w, "preview failed", 502)
		return
	}
	defer resp.Body.Close()
	mt, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	reader := bufio.NewReader(resp.Body)
	if mt == "application/octet-stream" || mt == "" {
		b, _ := reader.Peek(512)
		mt, _, _ = mime.ParseMediaType(http.DetectContentType(b))
	}
	if !strings.HasPrefix(mt, a.Kind+"/") {
		http.Error(w, "unsupported", 415)
		return
	}
	maxBytes := int64(1 << 30)
	if a.Kind == "image" {
		maxBytes = 24 << 20
	}
	if resp.ContentLength > maxBytes {
		http.Error(w, "preview too large", 413)
		return
	}
	w.Header().Set("Content-Type", mt)
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	if a.window == nil {
		w.Header().Set("Cache-Control", "private, max-age=300")
	}
	for _, h := range []string{"Content-Length", "Content-Range", "Accept-Ranges"} {
		if v := resp.Header.Get(h); v != "" {
			w.Header().Set(h, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, io.LimitReader(reader, maxBytes))
}
