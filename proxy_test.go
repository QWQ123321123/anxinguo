package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestParseProxyRange(t *testing.T) {
	cases := []struct {
		h       string
		size    int64
		start   int64
		end     int64
		partial bool
		ok      bool
	}{
		{"", 100, 0, 99, false, true},
		{"bytes=0-", 100, 0, 99, true, true},
		{"bytes=10-19", 100, 10, 19, true, true},
		{"bytes=90-200", 100, 90, 99, true, true},
		{"bytes=-10", 100, 90, 99, true, true},
		{"bytes=-200", 100, 0, 99, true, true},
		{"bytes=100-", 100, 0, 0, false, false},
		{"bytes=20-10", 100, 0, 0, false, false},
		{"bytes=0-1,4-5", 100, 0, 0, false, false},
		{"items=0-1", 100, 0, 0, false, false},
		{"bytes=-0", 100, 0, 0, false, false},
		{"bytes=0-", 0, 0, 0, false, false},
	}
	for _, c := range cases {
		start, end, partial, ok := parseProxyRange(c.h, c.size)
		if start != c.start || end != c.end || partial != c.partial || ok != c.ok {
			t.Errorf("parseProxyRange(%q, %d) = (%d, %d, %v, %v), want (%d, %d, %v, %v)",
				c.h, c.size, start, end, partial, ok, c.start, c.end, c.partial, c.ok)
		}
	}
}

func TestProxyServesRanges(t *testing.T) {
	data := []byte(strings.Repeat("0123456789", 1000))
	cdn := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, "video.mp4", time.Time{}, bytes.NewReader(data))
	}))
	defer cdn.Close()

	p, err := newProxy()
	if err != nil {
		t.Fatal(err)
	}
	defer p.close()
	src, _ := p.add([]string{cdn.URL}, int64(len(data)), nil)

	req, _ := http.NewRequest(http.MethodGet, src, nil)
	req.Header.Set("Range", "bytes=10-19")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusPartialContent || string(body) != string(data[10:20]) {
		t.Fatalf("range: %s %q", resp.Status, body)
	}
	if got := resp.Header.Get("Content-Range"); got != "bytes 10-19/10000" {
		t.Fatalf("Content-Range %q", got)
	}

	req, _ = http.NewRequest(http.MethodHead, src, nil)
	req.Header.Set("Range", "bytes=10-19")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusPartialContent || resp.ContentLength != 10 {
		t.Fatalf("head: %s %d", resp.Status, resp.ContentLength)
	}

	req, _ = http.NewRequest(http.MethodGet, src, nil)
	req.Header.Set("Range", "bytes=20000-")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusRequestedRangeNotSatisfiable {
		t.Fatalf("bad range: %s", resp.Status)
	}

	bad := strings.Replace(src, "/v/", "/v/nope", 1)
	if resp, err := http.Get(bad); err != nil || resp.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown token: %v %v", err, resp)
	}
}

func TestProxyFallsBackAndChecksHost(t *testing.T) {
	data := []byte("a clear stream, enough for a range test")
	cdn := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, "v.mp4", time.Time{}, bytes.NewReader(data))
	}))
	defer cdn.Close()

	p, err := newProxy()
	if err != nil {
		t.Fatal(err)
	}
	defer p.close()
	// The first URL refuses connections; the second answers.
	src, _ := p.add([]string{"http://127.0.0.1:1/x.mp4", cdn.URL}, int64(len(data)), nil)
	req, _ := http.NewRequest(http.MethodGet, src, nil)
	req.Header.Set("Range", "bytes=2-5")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusPartialContent || string(body) != "clea" {
		t.Fatalf("fallback: %s %q", resp.Status, body)
	}

	// A request addressed with another Host must not see the stream.
	req, _ = http.NewRequest(http.MethodGet, "http://"+p.host+"/", nil)
	req.Host = "evil.example"
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("other host: %s", resp.Status)
	}
}
