package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestVersionCodeOf(t *testing.T) {
	for in, want := range map[string]int64{
		"0.1.0": 100, "0.1.1": 101, "0.2.0": 200, "1.2.3": 10203,
		"v0.3.0": 300, "0.2": 200,
	} {
		if got := versionCodeOf(in); got != want {
			t.Errorf("versionCodeOf(%q) = %d, want %d", in, got, want)
		}
	}
	for _, bad := range []string{"", "x", "0"} {
		if got := versionCodeOf(bad); got != 0 {
			t.Errorf("versionCodeOf(%q) = %d, want 0", bad, got)
		}
	}
}

func TestFetchUpdate(t *testing.T) {
	payload := []byte(`{"version":"0.2.0","versionCode":200,"url":"https://example.com/a.apk","sha256":"` +
		"0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef" + `","notes":"new"}`)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(payload)
	}))
	defer srv.Close()

	info, err := fetchUpdate(t.Context(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if info.Version != "0.2.0" || info.VersionCode != 200 || info.Notes != "new" {
		t.Fatalf("manifest %+v", info)
	}

	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"version":"0.2.0"}`))
	}))
	defer bad.Close()
	if _, err := fetchUpdate(t.Context(), bad.URL); err == nil {
		t.Fatal("a manifest without a URL and hash was accepted")
	}
}

func TestFetchAPK(t *testing.T) {
	data := []byte("a test apk, not a real one")
	sum := sha256.Sum256(data)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(len(data)))
		_, _ = w.Write(data)
	}))
	defer srv.Close()

	a := &app{cacheDir: t.TempDir()}
	info := updateManifest{
		Version: "0.2.0",
		URL:     srv.URL + "/app.apk",
		SHA256:  hex.EncodeToString(sum[:]),
	}
	var last float64
	path, err := a.fetchAPK(t.Context(), info, func(p float64) { last = p })
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(data) {
		t.Fatalf("downloaded %q", got)
	}
	if filepath.Base(path) != "an-xin-guo-0.2.0.apk" {
		t.Fatalf("path %q", path)
	}
	if last != 1 {
		t.Fatalf("progress %v", last)
	}

	// A wrong hash must not leave an installable file.
	info.SHA256 = hex.EncodeToString(make([]byte, 32))
	if _, err := a.fetchAPK(t.Context(), info, nil); err == nil {
		t.Fatal("a bad hash was accepted")
	}
	if _, err := os.Stat(path[:len(path)-4] + ".part"); !os.IsNotExist(err) {
		t.Fatalf("a .part file was left behind: %v", err)
	}
}

func TestLoadUpdater(t *testing.T) {
	dir := t.TempDir()
	u := loadUpdater(dir)
	if u.url != defaultUpdateURL || u.skipped != "" {
		t.Fatalf("empty updater %+v", u)
	}
	data, _ := json.Marshal(updaterFile{URL: "https://example.com/u.json", Skipped: "0.3.0"})
	_ = os.WriteFile(updaterPath(dir), data, 0o644)
	u = loadUpdater(dir)
	if u.url != "https://example.com/u.json" || u.skipped != "0.3.0" {
		t.Fatalf("loaded updater %+v", u)
	}
}
