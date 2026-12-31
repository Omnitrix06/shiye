package main

import (
	"bufio"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed browser/embedded
var browserFiles embed.FS

// This window is owned by the tab that opened it. No other browser profiles
// are opened. All communication with the WebView is over the child's pipes.
var activeWindow *loginWindow // guarded by mu
var errClosed = errors.New("浏览窗口已关闭，请重新打开并登录")
var errPage = errors.New("浏览页面已变化，请回到目标网页重新提取")
var errRuntime = errors.New("登录浏览器启动失败，请确认已安装 Microsoft Edge WebView2 运行时")

type loginWindow struct {
	owner     string
	done      chan struct{}
	proc      *exec.Cmd
	input     io.WriteCloser
	cmdMu     sync.Mutex
	pendingMu sync.Mutex
	pending   map[string]chan string
	// The fields below are guarded by mu.
	epoch  int
	latest *Scan
	notice string
	ready  bool
}
type browserCommand struct {
	Op                   string
	Id, Link, Range, Key string
	Epoch                int
}
type browserEvent struct {
	Event, Id, Origin, Payload string
	Epoch                      int
}

func startWindow(owner string) (*loginWindow, error) {
	if runtime.GOOS != "windows" || runtime.GOARCH != "amd64" {
		return nil, errors.New("登录浏览器需要 Windows x64 版本")
	}
	dir, err := os.MkdirTemp("", "Shiye-Browser-")
	if err != nil {
		return nil, errors.New("无法创建临时浏览目录")
	}
	started := false
	defer func() {
		if !started {
			os.RemoveAll(dir)
		}
	}()
	for _, file := range []string{"ShiyeBrowser.exe", "Microsoft.Web.WebView2.WinForms.dll", "Microsoft.Web.WebView2.Core.dll", "WebView2Loader.dll"} {
		data, e := browserFiles.ReadFile("browser/embedded/" + file)
		if e != nil {
			return nil, errors.New("此构建缺少登录浏览器，请使用 Windows 发行版或执行 build.ps1")
		}
		if os.WriteFile(filepath.Join(dir, file), data, 0600) != nil {
			return nil, errors.New("无法释放浏览器组件")
		}
	}
	cmd := exec.Command(filepath.Join(dir, "ShiyeBrowser.exe"))
	cmd.Dir = dir
	stdout, e := cmd.StdoutPipe()
	if e != nil {
		return nil, errRuntime
	}
	in, e := cmd.StdinPipe()
	if e != nil {
		return nil, errRuntime
	}
	b := &loginWindow{owner: owner, done: make(chan struct{}), proc: cmd, input: in, pending: make(map[string]chan string)}
	if e = cmd.Start(); e != nil {
		return nil, errRuntime
	}
	started = true
	go b.receive(stdout)
	return b, nil
}

func (b *loginWindow) send(c browserCommand) error {
	b.cmdMu.Lock()
	defer b.cmdMu.Unlock()
	select {
	case <-b.done:
		return errClosed
	default:
	}
	if json.NewEncoder(b.input).Encode(c) != nil {
		return errClosed
	}
	return nil
}
func (b *loginWindow) receive(out io.ReadCloser) {
	reader := bufio.NewScanner(out)
	reader.Buffer(make([]byte, 65536), 16<<20)
	for reader.Scan() {
		var msg browserEvent
		if json.Unmarshal(reader.Bytes(), &msg) != nil {
			continue
		}
		if msg.Id != "" {
			b.pendingMu.Lock()
			ch := b.pending[msg.Id]
			b.pendingMu.Unlock()
			if ch != nil {
				select {
				case ch <- msg.Payload:
				default:
				}
			}
			continue
		}
		var scan *Scan
		if msg.Event == "capture" {
			scan = browserScan(msg, b)
		}
		mu.Lock()
		switch msg.Event {
		case "ready":
			b.ready = true
		case "navigating":
			if b.latest != nil {
				b.notice = "浏览窗口已跳转，请在目标页重新提取。"
			}
			b.epoch = msg.Epoch
			b.latest = nil
		case "capture":
			if msg.Epoch == b.epoch {
				b.latest = scan
				b.notice = ""
				if scan == nil {
					b.notice = "页面未能提取，请检查网页地址并重试。"
				}
			}
		case "error":
			b.notice = errRuntime.Error()
		}
		mu.Unlock()
	}
	close(b.done)
	b.input.Close()
	out.Close()
	b.proc.Wait()
	mu.Lock()
	if activeWindow == b {
		activeWindow = nil
		b.latest = nil
		lastSeen.Store(time.Now().Unix())
	}
	mu.Unlock()
	// A WebView renderer can hold a profile handle briefly after its controller closes.
	for i := 0; i < 15; i++ {
		if os.RemoveAll(b.proc.Dir) == nil {
			return
		}
		time.Sleep(time.Second)
	}
}

func browserScan(msg browserEvent, b *loginWindow) *Scan {
	base, e := parseSite(msg.Origin)
	if e != nil || base.RawQuery != "" || (base.Path != "" && base.Path != "/") {
		return nil
	}
	var p struct {
		Items   []struct{ Link, Kind, Name, Poster string }
		Limited bool
	}
	if msg.Payload == "null" || json.Unmarshal([]byte(msg.Payload), &p) != nil {
		return nil
	}
	if len(p.Items) > 3000 {
		return nil
	}
	s := newScan(base)
	s.Browser = true
	for _, item := range p.Items {
		if len(s.Items) >= limitItems {
			p.Limited = true
			break
		}
		kind := item.Kind
		if _, ok := groups[kind]; !ok {
			kind = ""
		}
		idx := s.add(base, item.Link, kind, item.Name)
		if idx < 0 {
			continue
		}
		if item.Poster != "" && s.Items[idx].Kind == "video" {
			if poster := s.add(base, item.Poster, "image", ""); poster >= 0 {
				s.Items[idx].Poster = poster + 1
			}
		}
	}
	for i := range s.Items {
		a := &s.Items[i]
		a.window = b
		a.epoch = msg.Epoch
		u, err := url.Parse(a.Link)
		a.sameSite = err == nil && sameOrigin(base, u)
	}
	if p.Limited {
		s.Note = "本页资源较多，已达到提取上限。"
	}
	return s
}
func sameOrigin(a, b *url.URL) bool {
	return a.Scheme == b.Scheme && identity(url.URL{Scheme: a.Scheme, Host: a.Host}) == identity(url.URL{Scheme: b.Scheme, Host: b.Host})
}

func browserAPI(w http.ResponseWriter, r *http.Request, token, raw, seen string) {
	switch r.URL.Path {
	case "/api/browser/open":
		target := ""
		if strings.TrimSpace(raw) != "" {
			parsed, e := parseSite(raw)
			if e != nil {
				send(w, nil, e)
				return
			}
			// A hash route may identify the requested screen in a single-page app.
			if _, fragment, ok := strings.Cut(raw, "#"); ok {
				parsed.Fragment, _ = url.PathUnescape(fragment)
			}
			target = parsed.String()
		}
		mu.Lock()
		if activeWindow != nil {
			mu.Unlock()
			send(w, nil, errors.New("已经打开一个登录浏览器，请先关闭原窗口"))
			return
		}
		b, e := startWindow(randomID())
		if e != nil {
			mu.Unlock()
			send(w, nil, e)
			return
		}
		activeWindow = b
		mu.Unlock()
		if e = b.send(browserCommand{Op: "open", Link: target}); e != nil {
			send(w, nil, e)
			return
		}
		send(w, map[string]string{"token": b.owner}, nil)
	case "/api/browser/status", "/api/browser/focus", "/api/browser/close":
		mu.Lock()
		b := activeWindow
		if b == nil || token != b.owner {
			mu.Unlock()
			send(w, map[string]any{"closed": true}, nil)
			return
		}
		scan, ready, notice := b.latest, b.ready, b.notice
		mu.Unlock()
		if r.URL.Path == "/api/browser/status" {
			data := map[string]any{"ready": ready, "notice": notice}
			if scan != nil {
				data["scanId"] = scan.ID
				if seen != scan.ID {
					data["result"] = scan
				}
			}
			send(w, data, nil)
			return
		}
		cmd := "focus"
		if r.URL.Path == "/api/browser/close" {
			cmd = "close"
		}
		send(w, true, b.send(browserCommand{Op: cmd}))
	default:
		http.NotFound(w, r)
	}
}

type transferReply struct {
	Pending, Done                                   bool
	Error, Type, Disposition, Length, Range, Accept string
	Status                                          int
	Data                                            []byte
}

func (b *loginWindow) request(ctx context.Context, c browserCommand) (transferReply, error) {
	var reply transferReply
	c.Id = randomID()
	ch := make(chan string, 1)
	b.pendingMu.Lock()
	b.pending[c.Id] = ch
	b.pendingMu.Unlock()
	defer func() { b.pendingMu.Lock(); delete(b.pending, c.Id); b.pendingMu.Unlock() }()
	if e := b.send(c); e != nil {
		return reply, e
	}
	select {
	case <-ctx.Done():
		return reply, ctx.Err()
	case <-b.done:
		return reply, errClosed
	case raw := <-ch:
		if raw == "" || raw == "null" || json.Unmarshal([]byte(raw), &reply) != nil {
			return reply, errPage
		}
		switch reply.Error {
		case "":
			return reply, nil
		case "login":
			return reply, errors.New("站点返回网页，请确认已登录且链接有效")
		case "http":
			return reply, fmt.Errorf("浏览器访问失败（HTTP %d），请确认登录状态和资源权限", reply.Status)
		case "expired", "origin":
			return reply, errPage
		default:
			return reply, errors.New("浏览器无法读取资源，可能受站点下载策略限制")
		}
	}
}

type browserStream struct {
	ctx  context.Context
	b    *loginWindow
	cmd  browserCommand
	data []byte
	eof  bool
}

func (s *browserStream) next() (transferReply, error) {
	ctx, cancel := context.WithTimeout(s.ctx, 45*time.Second)
	defer cancel()
	for {
		result, err := s.b.request(ctx, s.cmd)
		s.cmd.Op = "next"
		s.cmd.Link = ""
		s.cmd.Range = ""
		if err != nil || !result.Pending {
			return result, err
		}
		select {
		case <-ctx.Done():
			return transferReply{}, ctx.Err()
		case <-time.After(20 * time.Millisecond):
		}
	}
}
func (s *browserStream) Read(p []byte) (int, error) {
	if s.eof {
		return 0, io.EOF
	}
	if len(s.data) == 0 {
		result, err := s.next()
		if err != nil {
			return 0, err
		}
		if result.Done {
			s.eof = true
			return 0, io.EOF
		}
		if len(result.Data) == 0 {
			return 0, io.ErrUnexpectedEOF
		}
		s.data = result.Data
	}
	n := copy(p, s.data)
	s.data = s.data[n:]
	return n, nil
}
func (s *browserStream) Close() error {
	if !s.eof {
		s.eof = true
		s.b.send(browserCommand{Op: "abort", Epoch: s.cmd.Epoch, Key: s.cmd.Key})
	}
	return nil
}
func (a Asset) openFromWindow(ctx context.Context, br string) (*http.Response, error) {
	mu.Lock()
	ok := activeWindow == a.window && a.window.epoch == a.epoch
	mu.Unlock()
	if !ok {
		return nil, errPage
	}
	// External resources keep the original anonymous transport and network restrictions.
	if !a.sameSite {
		return fetch(ctx, a.Link, a.ref, br)
	}
	if !byteRange.MatchString(br) {
		br = ""
	}
	s := &browserStream{ctx: ctx, b: a.window, cmd: browserCommand{Op: "start", Key: randomID(), Link: a.Link, Epoch: a.epoch, Range: br}}
	result, err := s.next()
	if err != nil {
		s.Close()
		return nil, err
	}
	if result.Status != 200 && (result.Status != 206 || br == "") {
		s.Close()
		return nil, errors.New("浏览器没有返回完整的文件")
	}
	headers := make(http.Header)
	for k, v := range map[string]string{"Content-Type": result.Type, "Content-Disposition": result.Disposition, "Content-Range": result.Range, "Accept-Ranges": result.Accept} {
		if v != "" && len(v) < 8192 && !strings.ContainsAny(v, "\r\n") {
			headers.Set(k, v)
		}
	}
	size, e := strconv.ParseInt(result.Length, 10, 64)
	if e != nil || size < 0 {
		size = -1
	} else {
		headers.Set("Content-Length", strconv.FormatInt(size, 10))
	}
	return &http.Response{StatusCode: result.Status, Header: headers, Body: s, ContentLength: size}, nil
}
