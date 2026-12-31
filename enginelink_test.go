package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

// yt-dlp fetches links from this computer. A link to an admin page of
// İndirgen itself, direct or through a redirect, must not get its data.
func TestEngineCannotReadAdminData(t *testing.T) {
	for _, auth := range []string{"auto", "never"} {
		s, h := testServer(t, auth, "192.168.1.10:8899")
		s.tg = NewTelegram(s.cfg, s.queue, s.lib, "http://127.0.0.1:1")
		for _, p := range []string{"/api/backup", "/api/connect", "/api/storage", "/api/dirs", "/api/telegram", "/api/sessions"} {
			for _, m := range []string{"GET", "HEAD"} {
				req := httptest.NewRequest(m, p, nil)
				req.RemoteAddr = "127.0.0.1:5555"
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, req)
				if rec.Code != 403 {
					t.Errorf("auth %s: engine %s %s: %d", auth, m, p, rec.Code)
				}
			}
		}
	}
}

func TestIsInternalLink(t *testing.T) {
	for _, l := range []string{"http://localhost:8899/", "http://LOCALHOST./", "http://a.localhost/", "http://127.0.0.1:8899/api/backup",
		"http://127.9.9.9/", "http://[::1]/", "http://[::ffff:127.0.0.1]/", "http://0.0.0.0/", "http://[::]/", "http://169.254.169.254/",
		"http://[fe80::1]/", "http://127.1/", "http://2130706433/", "http://0x7f000001/", "http://0177.0.0.1/"} {
		if !isInternalLink(l) {
			t.Errorf("%s: want internal", l)
		}
	}
	for _, l := range []string{"https://www.youtube.com/watch?v=x", "http://192.168.1.20/a.mp4", "http://10.0.0.5:8000/a.mp4", "https://1.1.1.1/", "https://localhost.example/"} {
		if isInternalLink(l) {
			t.Errorf("%s: want allowed", l)
		}
	}
}

// The token alone cannot aim the engines at this computer; a paired device
// and this computer can.
func TestTokenCannotAddInternalLinks(t *testing.T) {
	s, h := testServer(t, "auto", "192.168.1.10:8899")
	paired := pairLogin(t, h, "192.168.1.60:1", uaLinux)
	const link = "http://127.0.0.1:8000/a.mp4"
	post := func(path, body, remote, bearer string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = remote
		if bearer != "" {
			req.Header.Set("Authorization", "Bearer "+bearer)
		} else if !strings.HasPrefix(remote, "127.") {
			req.AddCookie(paired)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	for _, p := range []string{"/api/add", "/api/probe", "/api/browse", "/api/subs"} {
		if r := post(p, `{"url":"`+link+`"}`, "192.168.1.70:1", s.cfg.Token); r.Code != 403 {
			t.Errorf("token %s: %d %s", p, r.Code, r.Body)
		}
	}
	jobs := `{"jobs":[{"url":"` + link + `","engine":"yt-dlp","opts":{"preset":"best"}}]}`
	if r := post("/api/jobs", jobs, "192.168.1.70:1", s.cfg.Token); !strings.Contains(r.Body.String(), `"added":null`) || len(s.queue.List()) != 0 {
		t.Errorf("token /api/jobs: %d %s", r.Code, r.Body)
	}
	for _, remote := range []string{"192.168.1.60:1", "127.0.0.1:1"} {
		if r := post("/api/jobs", jobs, remote, ""); strings.Contains(r.Body.String(), `"added":null`) {
			t.Errorf("%s /api/jobs: %d %s", remote, r.Code, r.Body)
		}
	}
}

// Telegram chats cannot queue links to this computer either.
func TestTelegramRefusesInternalLink(t *testing.T) {
	fake := newFakeTG(t)
	s, _ := testServer(t, "never", "127.0.0.1:8899")
	s.cfg.Telegram = TelegramConfig{Token: tgTestToken, Chats: []int64{42}}
	s.tg = NewTelegram(s.cfg, s.queue, s.lib, fake.srv.URL)
	m := &tgMessage{ID: 1, Text: "http://127.0.0.1:8000/a.mp4"}
	m.Chat.ID = 42
	s.tg.handle(t.Context(), tgTestToken, m)
	if l := fake.log(); len(s.queue.List()) != 0 || len(l) != 1 || !strings.Contains(l[0], "✗") {
		t.Fatalf("queued %d, replies %v", len(s.queue.List()), l)
	}
}
