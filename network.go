package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
	"time"
)

var errAddress = errors.New("仅支持公开的 HTTP 或 HTTPS 地址，不能访问本机、内网或特殊地址")
var excluded = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("100.64.0.0/10"), netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"), netip.MustParsePrefix("192.88.99.0/24"), netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"), netip.MustParsePrefix("203.0.113.0/24"), netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("2001::/23"), netip.MustParsePrefix("2001:db8::/32"), netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("3fff::/20"),
}

func public(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.Zone() != "" {
		return false
	}
	if ip.Is6() && ip.As16()[0]>>5 != 1 {
		return false
	}
	for _, block := range excluded {
		if block.Contains(ip) {
			return false
		}
	}
	return true
}

func valid(u *url.URL) bool {
	if u == nil || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.Hostname() == "" || len(u.String()) > 8192 {
		return false
	}
	if port := u.Port(); port != "" && port != "80" && port != "443" && port != "8080" && port != "8443" {
		return false
	}
	name := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if ip, err := netip.ParseAddr(name); err == nil {
		return public(ip)
	}
	return strings.Contains(name, ".") && !strings.HasSuffix(name, ".localhost") && !strings.HasSuffix(name, ".local") && !strings.ContainsAny(name, "\\%")
}

func parseSite(raw string) (*url.URL, error) {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "//") {
		raw = "https:" + raw
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || !valid(u) {
		return nil, errAddress
	}
	cleanURL(u)
	return u, nil
}

// net/url escapes paths, but writes RawQuery as-is. Keep parameter order,
// duplicate keys and existing escapes intact, especially for signed links.
func cleanURL(u *url.URL) {
	u.Fragment, u.RawFragment = "", ""
	u.Host = strings.ToLower(u.Host)
	const hex = "0123456789ABCDEF"
	var query strings.Builder
	for i := 0; i < len(u.RawQuery); i++ {
		b := u.RawQuery[i]
		if b <= ' ' || b >= 127 {
			query.WriteByte('%')
			query.WriteByte(hex[b>>4])
			query.WriteByte(hex[b&15])
		} else {
			query.WriteByte(b)
		}
	}
	u.RawQuery = query.String()
}

func identity(u url.URL) string {
	if (u.Scheme == "https" && u.Port() == "443") || (u.Scheme == "http" && u.Port() == "80") {
		u.Host = strings.TrimSuffix(u.Host, ":"+u.Port())
	}
	return u.String()
}

// Validate the resolved destination and connect to that same IP. Recheck every redirect.
func dial(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, errAddress
	}
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return nil, err
	}
	var d = net.Dialer{Timeout: 6 * time.Second, KeepAlive: 30 * time.Second}
	err = errAddress
	for _, v4 := range []bool{true, false} {
		for _, ip := range ips {
			if ip.Unmap().Is4() != v4 || !public(ip) {
				continue
			}
			var c net.Conn
			c, err = d.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
			if err == nil {
				return c, nil
			}
		}
	}
	return nil, err
}

var client = &http.Client{
	Transport: &http.Transport{DialContext: dial, ForceAttemptHTTP2: true, MaxIdleConns: 32, MaxConnsPerHost: 8,
		IdleConnTimeout: 45 * time.Second, TLSHandshakeTimeout: 9 * time.Second, ResponseHeaderTimeout: 15 * time.Second, MaxResponseHeaderBytes: 1 << 20},
	CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) >= 7 {
			return errors.New("重定向次数过多")
		}
		if !valid(r.URL) {
			return errAddress
		}
		cleanURL(r.URL)
		r.Header.Del("Referer")
		return nil
	},
}
var byteRange = regexp.MustCompile("^bytes=[0-9]{1,18}-[0-9]{0,18}$")

func fetch(ctx context.Context, raw, referer, br string) (*http.Response, error) {
	u, e := url.Parse(raw)
	if e != nil || !valid(u) {
		return nil, errAddress
	}
	req, e := http.NewRequestWithContext(ctx, "GET", raw, nil)
	if e != nil {
		return nil, errAddress
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/132.0.0.0 Safari/537.36 Shiye/1.0")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.7")
	if src, e := url.Parse(referer); e == nil && valid(src) && (u.Scheme == "https" || src.Scheme == "http") {
		src.Fragment = ""
		src.RawQuery = ""
		if !strings.EqualFold(src.Host, u.Host) {
			src.Path = "/"
			src.RawPath = ""
		}
		req.Header.Set("Referer", src.String())
	}
	if byteRange.MatchString(br) {
		req.Header.Set("Range", br)
	}
	resp, e := client.Do(req)
	if e != nil {
		if errors.Is(e, errAddress) {
			return nil, errAddress
		}
		if errors.Is(e, context.Canceled) {
			return nil, context.Canceled
		}
		if errors.Is(e, context.DeadlineExceeded) {
			return nil, errors.New("访问超时，请稍后重试")
		}
		if strings.Contains(e.Error(), "certificate") {
			return nil, errors.New("网站证书验证失败")
		}
		return nil, errors.New("无法连接网站，请检查网址和网络")
	}
	if resp.StatusCode != 200 && !(resp.StatusCode == 206 && br != "") {
		resp.Body.Close()
		switch resp.StatusCode {
		case 401, 403:
			return nil, fmt.Errorf("站点拒绝访问（HTTP %d），请使用公开链接", resp.StatusCode)
		case 404:
			return nil, errors.New("链接不存在（HTTP 404）")
		case 429:
			return nil, errors.New("站点限制了访问频率，请稍后重试")
		default:
			return nil, fmt.Errorf("站点返回 HTTP %d", resp.StatusCode)
		}
	}
	return resp, nil
}

func readLimited(r io.Reader, max int64) ([]byte, error) {
	b, e := io.ReadAll(io.LimitReader(r, max+1))
	if e != nil {
		return nil, errors.New("读取网页失败，请重试")
	}
	if int64(len(b)) > max {
		return nil, errors.New("页面超出解析大小限制")
	}
	return b, nil
}
