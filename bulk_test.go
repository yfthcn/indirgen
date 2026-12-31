package main

import (
	"compress/gzip"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func queueWith(t *testing.T, jobs ...*Job) *Queue {
	t.Helper()
	s, _ := testServer(t, "never", "127.0.0.1:8899")
	for _, j := range jobs {
		s.queue.jobs[j.ID] = j
	}
	return s.queue
}

// One pass over the jobs drops files and whole folders, and nothing whose
// name only starts the same.
func TestForgetFilesManyAtOnce(t *testing.T) {
	a := &Job{ID: "a", Status: StDone, Files: []string{"/lib/x/1.mp4", "/lib/x/deep/2.mp4", "/lib/xy/3.mp4", "/lib/x.mp4"}}
	b := &Job{ID: "b", Status: StDone, Files: []string{"/lib/4.mp4", "/lib/5.mp4"}}
	q := queueWith(t, a, b)
	q.ForgetFiles("/lib/x", "/lib/4.mp4")
	if want := []string{"/lib/xy/3.mp4", "/lib/x.mp4"}; !slices.Equal(a.Files, want) {
		t.Errorf("a: %v, want %v", a.Files, want)
	}
	if want := []string{"/lib/5.mp4"}; !slices.Equal(b.Files, want) {
		t.Errorf("b: %v, want %v", b.Files, want)
	}
	q.ForgetFiles()
	if len(a.Files) != 2 || len(b.Files) != 1 {
		t.Errorf("no paths changed something: %v %v", a.Files, b.Files)
	}
}

// Clients get file names, never the paths on this computer.
func TestJobViewHasNoPaths(t *testing.T) {
	q := queueWith(t, &Job{ID: "a", Status: StDone, Files: []string{"/lib/1.mp4"}, Existing: []string{"/lib/2.mp4"}})
	v := q.List()[0]
	if v.Files != nil || v.Existing != nil || !slices.Equal(v.FileNames, []string{"1.mp4"}) {
		t.Fatalf("%+v", v)
	}
	if j, _ := q.Get("a"); len(j.Existing) != 1 {
		t.Fatal("the record itself lost its files")
	}
}

// Clearing the list keeps downloaded files and running jobs, and removes
// the browser copies.
func TestClearFinishedKeepsFiles(t *testing.T) {
	q := queueWith(t)
	file := filepath.Join(t.TempDir(), "1.mp4")
	os.WriteFile(file, []byte("x"), 0o644)
	q.jobs["a"] = &Job{ID: "a", Status: StDone, Files: []string{file}, Opts: JobOptions{Mode: "library"}}
	q.jobs["b"] = &Job{ID: "b", Status: StDone, Opts: JobOptions{Mode: "temp"}}
	q.jobs["c"] = &Job{ID: "c", Status: StRunning}
	os.MkdirAll(q.tempDir("b"), 0o755)
	q.ClearFinished()
	if len(q.jobs) != 1 || q.jobs["c"] == nil {
		t.Errorf("jobs left: %v", q.jobs)
	}
	if !exists(file) || exists(q.tempDir("b")) {
		t.Errorf("file kept %v, temp folder left %v", exists(file), exists(q.tempDir("b")))
	}
}

func TestSortFilesByName(t *testing.T) {
	f := []LibFile{{Name: "b"}, {Name: "C"}, {Name: "A"}}
	sortFiles(f, "name")
	if f[0].Name+f[1].Name+f[2].Name != "AbC" {
		t.Fatalf("%v", f)
	}
}

func TestStaticGzip(t *testing.T) {
	h := staticHandler()
	get := func(url, enc, rng string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", url, nil)
		r.Header.Set("Accept-Encoding", enc)
		if rng != "" {
			r.Header.Set("Range", rng)
		}
		w := httptest.NewRecorder()
		h(w, r)
		return w
	}
	for _, url := range []string{"/", "/app.js", "/i18n.js", "/app.css"} {
		plain, gz := get(url, "", ""), get(url, "br, gzip", "")
		if plain.Header().Get("Content-Encoding") != "" || gz.Header().Get("Content-Encoding") != "gzip" ||
			gz.Header().Get("Vary") != "Accept-Encoding" || plain.Header().Get("Vary") != "Accept-Encoding" {
			t.Errorf("%s: headers %v / %v", url, plain.Header(), gz.Header())
			continue
		}
		if a, b := plain.Header().Get("Content-Type"), gz.Header().Get("Content-Type"); a != b {
			t.Errorf("%s: type %q / %q", url, a, b)
		}
		zr, err := gzip.NewReader(gz.Body)
		if err != nil {
			t.Fatal(err)
		}
		if body, _ := io.ReadAll(zr); string(body) != plain.Body.String() {
			t.Errorf("%s: gzip body differs", url)
		}
	}
	for _, x := range [][2]string{{"gzip;q=0", ""}, {"identity", ""}, {"gzip", "bytes=0-9"}} {
		if w := get("/app.js", x[0], x[1]); w.Header().Get("Content-Encoding") != "" {
			t.Errorf("%v: compressed", x)
		}
	}
	if w := get("/icon-192.png", "gzip", ""); w.Header().Get("Content-Encoding") != "" || !strings.HasPrefix(w.Header().Get("Content-Type"), "image/png") {
		t.Errorf("icon: %v", w.Header())
	}
}
