package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"anxinguo/internal/cenc"
)

// proxy serves clear bytes of CENC-protected episodes to the system player
// from 127.0.0.1. It learns the file's layout once, then decrypts each
// Range the player asks for as it downloads it, so playback starts after
// the moov box and seeking works without downloading the whole episode.
type proxy struct {
	host   string
	base   string
	client *http.Client
	srv    *http.Server

	mu      sync.Mutex
	streams map[string]*proxyStream
	order   []string
}

type proxyStream struct {
	urls   []string
	total  int64
	layout *cenc.Layout
}

func newProxy() (*proxy, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	p := &proxy{
		host: ln.Addr().String(),
		client: &http.Client{Transport: &http.Transport{
			ResponseHeaderTimeout: 20 * time.Second,
			MaxIdleConnsPerHost:   8,
		}},
		streams: map[string]*proxyStream{},
	}
	p.base = "http://" + p.host + "/" + proxyRandomHex(12)
	p.srv = &http.Server{Handler: p, ReadHeaderTimeout: 10 * time.Second}
	go p.srv.Serve(ln)
	return p, nil
}

// close stops the loopback server (tests, and a clean shutdown).
func (p *proxy) close() {
	if p.srv != nil {
		_ = p.srv.Close()
	}
}

func proxyRandomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// add registers an episode's file and returns the URL to play from, and
// the token that names it.
func (p *proxy) add(urls []string, total int64, layout *cenc.Layout) (string, string) {
	token := proxyRandomHex(8)
	p.mu.Lock()
	p.streams[token] = &proxyStream{urls: urls, total: total, layout: layout}
	p.order = append(p.order, token)
	// Keep the one playing and the prefetched ones; a rapid swipe must not
	// pull the stream out from under the player.
	for len(p.order) > 12 {
		delete(p.streams, p.order[0])
		p.order = p.order[1:]
	}
	p.mu.Unlock()
	log.Printf("proxy: stream %s: %d bytes, protected=%v", token, total, layout != nil)
	return p.base + "/v/" + token + ".mp4", token
}

// has reports whether a token is still registered.
func (p *proxy) has(token string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	_, ok := p.streams[token]
	return ok
}

func (p *proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if r.Host != p.host {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	prefix := strings.TrimPrefix(p.base, "http://"+p.host)
	rest, ok := strings.CutPrefix(r.URL.Path, prefix+"/")
	if !ok {
		http.NotFound(w, r)
		return
	}
	if strings.HasPrefix(rest, "v/") {
		token := strings.TrimSuffix(strings.TrimPrefix(rest, "v/"), ".mp4")
		rng := r.Header.Get("Range")
		if rng == "" || strings.HasPrefix(rng, "bytes=0-") {
			log.Printf("proxy: %s %s", r.Method, rng)
		}
		p.mu.Lock()
		s := p.streams[token]
		p.mu.Unlock()
		if s == nil {
			http.NotFound(w, r)
			return
		}
		p.serve(w, r, s)
		return
	}
	http.NotFound(w, r)
}

func (p *proxy) serve(w http.ResponseWriter, r *http.Request, s *proxyStream) {
	start, end, partial, ok := parseProxyRange(r.Header.Get("Range"), s.total)
	if !ok {
		w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", s.total))
		w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
		return
	}
	var body io.ReadCloser
	if r.Method != http.MethodHead {
		var err error
		body, err = p.open(r.Context(), s, start, end)
		if err != nil {
			log.Printf("proxy: upstream: %v", err)
			http.Error(w, "upstream unavailable", http.StatusBadGateway)
			return
		}
		defer body.Close()
	}
	h := w.Header()
	h.Set("Content-Type", "video/mp4")
	h.Set("Accept-Ranges", "bytes")
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Length", strconv.FormatInt(end-start+1, 10))
	if partial {
		h.Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, s.total))
		w.WriteHeader(http.StatusPartialContent)
	} else {
		w.WriteHeader(http.StatusOK)
	}
	if body == nil {
		return
	}
	flusher, _ := w.(http.Flusher)
	buf := make([]byte, 64<<10)
	for pos := start; pos <= end; {
		n, rerr := body.Read(buf[:min(int64(len(buf)), end-pos+1)])
		if n > 0 {
			chunk := buf[:n]
			if s.layout != nil {
				s.layout.Decrypt(chunk, pos)
			}
			if _, werr := w.Write(chunk); werr != nil {
				return // the player let go of this range
			}
			if flusher != nil {
				flusher.Flush()
			}
			pos += int64(n)
		}
		if rerr != nil {
			return
		}
	}
}

// open starts reading bytes a to b of the stream from the URL that
// answered, else the other.
func (p *proxy) open(ctx context.Context, s *proxyStream, a, b int64) (io.ReadCloser, error) {
	var lastErr error
	for _, u := range s.urls {
		resp, err := p.get(ctx, u, a, b)
		if err != nil {
			lastErr = err
			continue
		}
		if resp.StatusCode == http.StatusOK && a > 0 {
			if _, err := io.CopyN(io.Discard, resp.Body, a); err != nil {
				resp.Body.Close()
				lastErr = err
				continue
			}
		}
		return resp.Body, nil
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("no stream URL")
	}
	return nil, lastErr
}

func (p *proxy) get(ctx context.Context, raw string, a, b int64) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", a, b))
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusPartialContent && resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("CDN answered %s", resp.Status)
	}
	return resp, nil
}

// parseProxyRange reads a Range header of one range against a file of
// size bytes; partial is false for no header.
func parseProxyRange(h string, size int64) (start, end int64, partial, ok bool) {
	if h == "" {
		return 0, size - 1, false, size > 0
	}
	spec, found := strings.CutPrefix(h, "bytes=")
	if !found || strings.Contains(spec, ",") {
		return 0, 0, false, false
	}
	first, last, found := strings.Cut(strings.TrimSpace(spec), "-")
	if !found {
		return 0, 0, false, false
	}
	if first == "" { // the last n bytes
		n, err := strconv.ParseInt(last, 10, 64)
		if err != nil || n <= 0 {
			return 0, 0, false, false
		}
		return max(0, size-n), size - 1, true, size > 0
	}
	start, err := strconv.ParseInt(first, 10, 64)
	if err != nil || start < 0 || start >= size {
		return 0, 0, false, false
	}
	end = size - 1
	if last != "" {
		if end, err = strconv.ParseInt(last, 10, 64); err != nil || end < start {
			return 0, 0, false, false
		}
		end = min(end, size-1)
	}
	return start, end, true, true
}
