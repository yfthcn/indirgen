package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStorageSettings(t *testing.T) {
	s, h := testServer(t, "never", "127.0.0.1:8899")
	s.cfg.fileLibrary = s.cfg.Library
	call := func(method, path, body string) (int, map[string]any) {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		var m map[string]any
		json.Unmarshal(rec.Body.Bytes(), &m)
		return rec.Code, m
	}
	t.Setenv("HOME", t.TempDir()) // the archive must be below home
	newLib := filepath.Join(os.Getenv("HOME"), "Arşiv", "Videolar")
	code, m := call("POST", "/api/storage", `{"library":"`+newLib+`","layout":"flat"}`)
	if code != 200 {
		t.Fatalf("%d %v", code, m)
	}
	st := s.cfg.Storage()
	if st.Pending != newLib || st.Library == newLib || st.Layout != "flat" || !isDir(newLib) {
		t.Fatalf("%+v", st)
	}
	raw, _ := os.ReadFile(s.cfg.path())
	if !strings.Contains(string(raw), `"library": "`+newLib+`"`) || !strings.Contains(string(raw), `"layout": "flat"`) {
		t.Fatalf("config.json:\n%s", raw)
	}
	// Choosing the folder in use again clears the pending change.
	if code, _ := call("POST", "/api/storage", `{"library":"`+s.cfg.Library+`"}`); code != 200 || s.cfg.Storage().Pending != "" {
		t.Fatalf("revert: %d %+v", code, s.cfg.Storage())
	}
	for _, bad := range []string{"relative/dir", "/", s.cfg.dataDir, filepath.Join(s.cfg.dataDir, "x"), filepath.Dir(s.cfg.dataDir)} {
		if code, _ := call("POST", "/api/storage", `{"library":"`+bad+`"}`); code != 400 {
			t.Errorf("accepted %q", bad)
		}
	}
	if code, _ := call("POST", "/api/storage", `{"layout":"weird"}`); code != 400 {
		t.Error("bad layout accepted")
	}
	// -library on the command line (Docker): read-only here.
	s.cfg.libraryFlag = true
	if code, _ := call("POST", "/api/storage", `{"library":"`+newLib+`"}`); code != 400 {
		t.Error("changed a -library folder")
	}
	s.cfg.libraryFlag = false

	// Folder picker: lists folders only, creates one, rejects odd names.
	base := t.TempDir()
	os.Mkdir(filepath.Join(base, "B"), 0o755)
	os.Mkdir(filepath.Join(base, "a"), 0o755)
	os.Mkdir(filepath.Join(base, ".gizli"), 0o755)
	os.WriteFile(filepath.Join(base, "dosya.txt"), nil, 0o644)
	code, m = call("GET", "/api/dirs?path="+base, "")
	if dirs, _ := json.Marshal(m["dirs"]); code != 200 || string(dirs) != `["a","B"]` || m["writable"] != true {
		t.Fatalf("%d %v", code, m)
	}
	if code, m = call("POST", "/api/dirs", `{"path":"`+base+`","name":"Yeni Klasör"}`); code != 200 || m["path"] != filepath.Join(base, "Yeni Klasör") {
		t.Fatalf("mkdir %d %v", code, m)
	}
	for _, bad := range []string{"..", "a/b", "", "."} {
		if code, _ := call("POST", "/api/dirs", `{"path":"`+base+`","name":"`+bad+`"}`); code != 400 {
			t.Errorf("mkdir accepted %q", bad)
		}
	}
}

func TestFlatLayoutArgs(t *testing.T) {
	a := strings.Join(ytdlpArgs(JobOptions{Preset: "best"}, ytdlpPaths{Flat: true}, "https://a.b/c"), "\n")
	if !strings.Contains(a, "-o\n%(upload_date>%Y-%m-%d|0000-00-00)s - %(title).150B [%(id)s].%(ext)s") {
		t.Fatalf("%s", a)
	}
	a = strings.Join(ytdlpArgs(JobOptions{Preset: "best"}, ytdlpPaths{}, "https://a.b/c"), "\n")
	if !strings.Contains(a, "-o\n%(extractor_key)s/") {
		t.Fatal("site layout changed")
	}
}

// varTemp makes a writable folder below /var (a system folder) for the
// deny rule, removed after the test.
func varTemp(t *testing.T) string {
	t.Helper()
	d, err := os.MkdirTemp("/var/tmp", "indirgen-test-")
	if err != nil {
		t.Skipf("no writable /var/tmp: %v", err)
	}
	t.Cleanup(func() { os.RemoveAll(d) })
	return d
}

// The archive is served to every device with the token: it must never be a
// hidden folder (~/.ssh, ~/.gnupg) or a system folder (/etc, /var …), not even
// through a symlink. Any other writable folder can be, such as a disk
// mounted at /data or /tank.
func TestLibraryDirMustBeOrdinaryFolder(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	cfg := &Config{dataDir: t.TempDir()}
	cfg.applyDefaults()
	sys := varTemp(t)
	os.Mkdir(filepath.Join(home, ".gizli"), 0o700)
	os.Symlink(filepath.Join(home, ".gizli"), filepath.Join(home, "Videolar-link"))
	os.Symlink(sys, filepath.Join(home, "sistem-link"))
	for _, x := range []struct{ dir, want string }{
		{"~/.ssh", "gizli klasör"},
		{filepath.Join(home, ".gnupg"), "gizli klasör"},
		{filepath.Join(home, "a", ".config", "b"), "gizli klasör"},
		{filepath.Join(home, "Videolar-link"), "gizli klasör"},
		{filepath.Join(home, "Videolar-link", "yeni"), "gizli klasör"},
		{"/etc/indirgen", "sistem klasörü"},
		{"/usr/local/indirgen", "sistem klasörü"},
		{filepath.Join(sys, "arsiv"), "sistem klasörü"},
		{filepath.Join(home, "sistem-link"), "sistem klasörü"},
	} {
		if _, err := cfg.checkLibraryDir(x.dir); err == nil || !strings.Contains(err.Error(), x.want) {
			t.Errorf("%q: %v, want %q", x.dir, err, x.want)
		}
	}
	for _, p := range []string{filepath.Join(home, ".ssh"), filepath.Join(home, ".gizli", "yeni"), filepath.Join(sys, "arsiv")} {
		if _, err := os.Stat(p); err == nil {
			t.Errorf("created %s", p)
		}
	}
	if got, err := cfg.checkLibraryDir("~/Videolar/İndirgen"); err != nil || got != filepath.Join(home, "Videolar", "İndirgen") {
		t.Errorf("home folder: %q %v", got, err)
	}
	data := filepath.Join(t.TempDir(), "data", "arsiv") // outside home, like /data or /tank
	if got, err := cfg.checkLibraryDir(data); err != nil || got != data {
		t.Errorf("disk outside home: %q %v", got, err)
	}
}

// The folder already in use stays choosable (to cancel a pending change)
// even when it lies in a system folder.
func TestLibraryDirInUseStaysChoosable(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	cfg := &Config{dataDir: t.TempDir()}
	cfg.applyDefaults()
	cfg.Library = varTemp(t)
	if got, err := cfg.checkLibraryDir(cfg.Library); err != nil || got != cfg.Library {
		t.Fatalf("folder in use: %q %v", got, err)
	}
	if _, err := cfg.checkLibraryDir(filepath.Join(cfg.Library, "alt")); err == nil {
		t.Fatal("a new folder below /var accepted")
	}
}

// Where home itself lies below a system folder (Fedora Atomic: /home is a
// link to /var/home), folders in it are still allowed.
func TestLibraryDirInHomeBelowSystemFolder(t *testing.T) {
	home := varTemp(t)
	t.Setenv("HOME", home)
	cfg := &Config{dataDir: t.TempDir()}
	cfg.applyDefaults()
	if got, err := cfg.checkLibraryDir("~/Videolar"); err != nil || got != filepath.Join(home, "Videolar") {
		t.Fatalf("home below /var: %q %v", got, err)
	}
	link := filepath.Join(t.TempDir(), "home") // HOME=/home/u where /home → /var/home
	os.Symlink(home, link)
	t.Setenv("HOME", link)
	if got, err := cfg.checkLibraryDir("~/Filmler"); err != nil || got != filepath.Join(link, "Filmler") {
		t.Fatalf("home linked below /var: %q %v", got, err)
	}
}
