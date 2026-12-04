package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// migrationHome is a fresh home with no XDG or İndirgen overrides; it returns
// the home and the share folder.
func migrationHome(t *testing.T) (home, share string) {
	t.Helper()
	home = t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("INDIRGEN_DATA", "")
	return home, filepath.Join(home, ".local", "share")
}

func writeTree(t *testing.T, root string, files ...string) {
	t.Helper()
	for _, f := range files {
		p := filepath.Join(root, filepath.FromSlash(f))
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(f), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func zipNames(t *testing.T, path string) []string {
	t.Helper()
	zr, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	var names []string
	for _, f := range zr.File {
		names = append(names, f.Name)
	}
	slices.Sort(names)
	return names
}

func TestDefaultDataDirInVendorFolder(t *testing.T) {
	home, _ := migrationHome(t)
	if got, want := defaultDataDir(), filepath.Join(home, ".local", "share", "kaktusdev", "indirgen"); got != want {
		t.Fatalf("default %q, want %q", got, want)
	}
	t.Setenv("XDG_DATA_HOME", "/x/data")
	if got := defaultDataDir(); got != "/x/data/kaktusdev/indirgen" {
		t.Fatalf("XDG default %q", got)
	}
	t.Setenv("INDIRGEN_DATA", "/y")
	if got := defaultDataDir(); got != "/y" {
		t.Fatalf("INDIRGEN_DATA %q", got)
	}
}

// The pre-1.1.0 folder moves to the vendor folder in one rename, after a
// backup of everything except the re-downloadable engines and partial files.
func TestMigrateDataDirMovesOldFolder(t *testing.T) {
	_, share := migrationHome(t)
	old, cur := filepath.Join(share, "indirgen"), filepath.Join(share, "kaktusdev", "indirgen")
	writeTree(t, old, "config.json", "jobs.json", "cookies/example.com.txt", "archive/yt-dlp.txt",
		"engines/yt-dlp/yt-dlp", "parts/j1/a.part", "temp/j2/video.mp4")

	got, err := migrateDataDir(cur)
	if err != nil {
		t.Fatal(err)
	}
	if got != cur {
		t.Fatalf("uses %q, want %q", got, cur)
	}
	if exists(old) {
		t.Fatal("old folder still there")
	}
	for _, f := range []string{"config.json", "cookies/example.com.txt", "engines/yt-dlp/yt-dlp", "parts/j1/a.part"} {
		if b, err := os.ReadFile(filepath.Join(cur, filepath.FromSlash(f))); err != nil || string(b) != f {
			t.Errorf("%s not moved: %v", f, err)
		}
	}
	backups, _ := filepath.Glob(filepath.Join(share, "kaktusdev", "indirgen-yedek-*.zip"))
	if len(backups) != 1 {
		t.Fatalf("backups: %v", backups)
	}
	want := []string{"archive/yt-dlp.txt", "config.json", "cookies/example.com.txt", "jobs.json"}
	if got := zipNames(t, backups[0]); !slices.Equal(got, want) {
		t.Fatalf("backup holds %v, want %v", got, want)
	}
	if st, err := os.Stat(backups[0]); err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("backup mode: %v %v", st.Mode(), err)
	}
	// Second start: nothing left to move.
	if got, err := migrateDataDir(cur); err != nil || got != cur {
		t.Fatalf("second run: %q %v", got, err)
	}
}

// A service installed by 1.0 passes the old folder with -data: it is moved
// too and the new folder is used.
func TestMigrateDataDirFromOldUnitFlag(t *testing.T) {
	_, share := migrationHome(t)
	t.Setenv("XDG_DATA_HOME", share)
	old, cur := filepath.Join(share, "indirgen"), filepath.Join(share, "kaktusdev", "indirgen")
	writeTree(t, old, "jobs.json")
	got, err := migrateDataDir(old)
	if err != nil || got != cur {
		t.Fatalf("got %q %v, want %q", got, err, cur)
	}
	if !exists(filepath.Join(cur, "jobs.json")) || exists(old) {
		t.Fatal("not moved")
	}
	// Later starts of that service keep finding the new folder.
	if got, err := migrateDataDir(old); err != nil || got != cur {
		t.Fatalf("after move: %q %v", got, err)
	}
}

func TestMigrateDataDirLeavesOthersAlone(t *testing.T) {
	home, share := migrationHome(t)
	old, cur := filepath.Join(share, "indirgen"), filepath.Join(share, "kaktusdev", "indirgen")

	// Both exist: never merged, the new one wins, the old one stays.
	writeTree(t, old, "config.json")
	writeTree(t, cur, "config.json")
	if got, err := migrateDataDir(cur); err != nil || got != cur {
		t.Fatalf("both: %q %v", got, err)
	}
	if !exists(filepath.Join(old, "config.json")) {
		t.Fatal("old folder touched")
	}

	// A custom folder is never redirected.
	custom := filepath.Join(home, "veri")
	if got, err := migrateDataDir(custom); err != nil || got != custom {
		t.Fatalf("custom: %q %v", got, err)
	}

	// A folder with the old name but not İndirgen's files is not moved.
	_, share = migrationHome(t)
	old, cur = filepath.Join(share, "indirgen"), filepath.Join(share, "kaktusdev", "indirgen")
	writeTree(t, old, "notes.txt")
	if got, err := migrateDataDir(cur); err != nil || got != cur {
		t.Fatalf("foreign: %q %v", got, err)
	}
	if !exists(filepath.Join(old, "notes.txt")) || exists(cur) {
		t.Fatal("foreign folder moved")
	}
}

// A failed rename stops with an error and leaves the old folder whole.
func TestMigrateDataDirRenameFails(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores folder permissions")
	}
	_, share := migrationHome(t)
	old, cur := filepath.Join(share, "indirgen"), filepath.Join(share, "kaktusdev", "indirgen")
	writeTree(t, old, "config.json", "engines/x")
	if err := os.MkdirAll(filepath.Dir(cur), 0o755); err != nil {
		t.Fatal(err)
	}
	// The backup can still be written, but nothing can leave share/.
	if err := os.Chmod(share, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(share, 0o755) })
	if _, err := migrateDataDir(cur); err == nil {
		t.Fatal("no error")
	}
	if !exists(filepath.Join(old, "config.json")) || !exists(filepath.Join(old, "engines", "x")) || exists(cur) {
		t.Fatal("half migrated")
	}
}

// status and uninstall look where the data is, without moving anything.
func TestLegacyDataMove(t *testing.T) {
	_, share := migrationHome(t)
	old, cur := filepath.Join(share, "indirgen"), filepath.Join(share, "kaktusdev", "indirgen")
	if to, from := legacyDataMove(old); to != cur || from != "" {
		t.Fatalf("nothing anywhere: %q %q", to, from)
	}
	writeTree(t, old, "config.json")
	for _, d := range []string{old, cur} {
		if to, from := legacyDataMove(d); to != cur || from != old {
			t.Fatalf("%s, old not moved yet: %q %q", d, to, from)
		}
	}
	if exists(cur) {
		t.Fatal("legacyDataMove created the new folder")
	}
}

// uninstall -purge and status follow the data: with a 1.0 unit (-data at the
// old folder) after the move they look at the new folder, before it at the old.
func TestInstalledConfigFollowsMove(t *testing.T) {
	home, share := migrationHome(t)
	t.Setenv("XDG_CONFIG_HOME", "")
	old, cur := filepath.Join(share, "indirgen"), filepath.Join(share, "kaktusdev", "indirgen")
	unit := filepath.Join(home, ".config", "systemd", "user", serviceName)
	if err := os.MkdirAll(filepath.Dir(unit), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(unit, []byte(unitFile("/b/indirgen", old)), 0o644); err != nil {
		t.Fatal(err)
	}
	writeTree(t, old, "config.json")
	if got := installedConfig(defaultDataDir(), false).dataDir; got != old {
		t.Fatalf("before the move: %q, want %q", got, old)
	}
	if err := os.MkdirAll(filepath.Dir(cur), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(old, cur); err != nil {
		t.Fatal(err)
	}
	if got := installedConfig(defaultDataDir(), false).dataDir; got != cur {
		t.Fatalf("after the move: %q, want %q", got, cur)
	}
}
