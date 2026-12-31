package main

import (
	"archive/zip"
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Any installed browser extension can POST to this computer without
// permission: its origin may add links and nothing else.
func TestExtensionOriginOnlyAddsLinks(t *testing.T) {
	s, _ := testServer(t, "auto", "127.0.0.1:8899")
	h := s.Handler()
	post := func(path, origin string) int {
		req := httptest.NewRequest("POST", path, strings.NewReader("https://youtu.be/c3"))
		req.Header.Set("Content-Type", "text/plain")
		req.Header.Set("Origin", origin)
		req.RemoteAddr = "127.0.0.1:5555"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	for _, o := range []string{"chrome-extension://abcdef", "moz-extension://uuid"} {
		if c := post("/api/add", o); c != http.StatusOK {
			t.Errorf("%s /api/add: %d", o, c)
		}
		for _, p := range []string{"/api/backup", "/api/telegram/pair", "/api/sessions/revoke-others", "/api/token/rotate", "/api/pair", "/api/jobs/clear", "/api/settings"} {
			if c := post(p, o); c != http.StatusForbidden {
				t.Errorf("%s %s: %d", o, p, c)
			}
		}
	}
}

// Many files, each under the limit, must not unpack to more than the limit.
func TestRestoreLimitsUnpackedTotal(t *testing.T) {
	s, _ := testServer(t, "auto", "127.0.0.1:8899")
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	chunk := make([]byte, 1<<20)
	for _, name := range []string{"archive/yt-dlp.txt", "archive/gallery-dl.sqlite3"} {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		for range maxBackup>>20/2 + 1 {
			w.Write(chunk)
		}
	}
	zw.Close()
	if _, err := s.restore(buf.Bytes()); err == nil || !strings.Contains(err.Error(), "çok büyük") {
		t.Fatalf("a %d byte ZIP that unpacks over the limit: %v", buf.Len(), err)
	}
}
