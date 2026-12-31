package main

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// migrationHome is a fresh home with no XDG or İndirgen overrides and a quiet
// system (no service, free port); it returns the home and the share folder.
func migrationHome(t *testing.T) (home, share string) {
	t.Helper()
	home = t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("INDIRGEN_DATA", "")
	fakeMoveSystem(t, false, false)
	return home, filepath.Join(home, ".local", "share")
}

// fakeMoveSystem replaces the move's system calls, so no test reaches the real
// systemctl or a real port; it returns the systemctl calls made.
func fakeMoveSystem(t *testing.T, serviceUp, portUp bool) *[]string {
	t.Helper()
	sc, pb, sr := migrateSystemctl, legacyPortBusy, otherServiceRunning
	t.Cleanup(func() { migrateSystemctl, legacyPortBusy, otherServiceRunning = sc, pb, sr })
	calls, active := &[]string{}, serviceUp
	migrateSystemctl = func(args ...string) error {
		*calls = append(*calls, strings.Join(args, " "))
		switch args[0] {
		case "stop":
			active = false
		case "start":
			active = true
		}
		return nil
	}
	legacyPortBusy = func(string) bool { return portUp }
	otherServiceRunning = func() bool { return active }
	return calls
}

func backupsIn(t *testing.T, share string) []string {
	t.Helper()
	b, _ := filepath.Glob(filepath.Join(share, "kaktusdev", "indirgen-yedek-*.zip"))
	return b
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

	got, err := migrateDataDir(cur, false, false)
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
	if got, err := migrateDataDir(cur, false, false); err != nil || got != cur {
		t.Fatalf("second run: %q %v", got, err)
	}
}

// A service installed by 1.0 passes the old folder with -data: it is moved
// too, the new folder is used and the unit is rewritten to name it. After
// that run -data with the old folder is taken as given.
func TestMigrateDataDirFromOldUnitFlag(t *testing.T) {
	home, share := migrationHome(t)
	calls := fakeMoveSystem(t, false, false)
	t.Setenv("XDG_DATA_HOME", share)
	old, cur := filepath.Join(share, "indirgen"), filepath.Join(share, "kaktusdev", "indirgen")
	unit := filepath.Join(home, ".config", "systemd", "user", serviceName)
	bin := filepath.Join(home, ".local", "bin", "indirgen")
	if err := writeFile(unit, unitFile(bin, old), 0o644); err != nil {
		t.Fatal(err)
	}
	writeTree(t, old, "jobs.json")
	got, err := migrateDataDir(old, true, false)
	if err != nil || got != cur {
		t.Fatalf("got %q %v, want %q", got, err, cur)
	}
	if !exists(filepath.Join(cur, "jobs.json")) || exists(old) {
		t.Fatal("not moved")
	}
	if d := unitDataDir(unit); d != cur {
		t.Fatalf("unit -data %q, want %q", d, cur)
	}
	if raw, _ := os.ReadFile(unit); string(raw) != unitFile(bin, cur) {
		t.Fatalf("unit:\n%s", raw)
	}
	if !slices.Equal(*calls, []string{"daemon-reload"}) {
		t.Fatalf("systemctl calls %v", *calls)
	}
	// No lasting alias: the old folder is used as given from now on.
	if got, err := migrateDataDir(old, true, false); err != nil || got != old {
		t.Fatalf("after move: %q %v", got, err)
	}
}

// A unit that names another folder is left alone.
func TestMigrateDataDirKeepsOtherUnit(t *testing.T) {
	home, share := migrationHome(t)
	calls := fakeMoveSystem(t, false, false)
	old, cur := filepath.Join(share, "indirgen"), filepath.Join(share, "kaktusdev", "indirgen")
	unit := filepath.Join(home, ".config", "systemd", "user", serviceName)
	custom := unitFile("/b/indirgen", filepath.Join(home, "veri"))
	if err := writeFile(unit, custom, 0o644); err != nil {
		t.Fatal(err)
	}
	writeTree(t, old, "config.json")
	if got, err := migrateDataDir(cur, false, false); err != nil || got != cur {
		t.Fatalf("%q %v", got, err)
	}
	if raw, _ := os.ReadFile(unit); string(raw) != custom || len(*calls) != 0 {
		t.Fatalf("unit touched: %v\n%s", *calls, raw)
	}
}

// INDIRGEN_DATA is used as given, even when it names the old folder.
func TestMigrateDataDirNeverRedirectsEnv(t *testing.T) {
	_, share := migrationHome(t)
	old, cur := filepath.Join(share, "indirgen"), filepath.Join(share, "kaktusdev", "indirgen")
	writeTree(t, old, "config.json")
	t.Setenv("INDIRGEN_DATA", old)
	if got, err := migrateDataDir(defaultDataDir(), false, false); err != nil || got != old {
		t.Fatalf("%q %v", got, err)
	}
	if to, from := legacyDataMove(defaultDataDir(), false); to != old || from != "" {
		t.Fatalf("legacyDataMove %q %q", to, from)
	}
	if !exists(filepath.Join(old, "config.json")) || exists(cur) {
		t.Fatal("moved")
	}
}

// The engines' state names absolute folders under the data folder: after the
// move they point into the new folder and the managed copies stay in use.
func TestMigrateDataDirRewritesEngineState(t *testing.T) {
	_, share := migrationHome(t)
	old, cur := filepath.Join(share, "indirgen"), filepath.Join(share, "kaktusdev", "indirgen")
	writeTree(t, old, "engines/yt-dlp/2026.11.01/yt-dlp", "engines/yt-dlp/2026.10.01/yt-dlp")
	if err := os.WriteFile(filepath.Join(old, "config.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	state := fmt.Sprintf(`[
  {"name": "yt-dlp", "source": "managed", "version": "2026.11.01",
   "dir": "%[1]s/engines/yt-dlp/2026.11.01", "path": "%[1]s/engines/yt-dlp/2026.11.01/yt-dlp",
   "previous": "%[1]s/engines/yt-dlp/2026.10.01", "verified": true, "updating": false, "required": true, "available": true},
  {"name": "ffmpeg", "source": "system", "version": "7.1", "dir": "/usr/bin", "path": "/usr/bin/ffmpeg",
   "verified": false, "updating": false, "required": false, "available": true}
]`, old)
	if err := os.WriteFile(filepath.Join(old, "engines", "state.json"), []byte(state), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := migrateDataDir(cur, false, false); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(cur, "engines", "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	var list []EngineState
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatal(err)
	}
	byName := map[string]EngineState{}
	for _, s := range list {
		byName[s.Name] = s
	}
	y := byName["yt-dlp"]
	if y.Dir != cur+"/engines/yt-dlp/2026.11.01" || y.Path != cur+"/engines/yt-dlp/2026.11.01/yt-dlp" ||
		y.Previous != cur+"/engines/yt-dlp/2026.10.01" || y.Version != "2026.11.01" || !y.Verified {
		t.Fatalf("yt-dlp: %+v", y)
	}
	if f := byName["ffmpeg"]; f.Path != "/usr/bin/ffmpeg" || f.Dir != "/usr/bin" {
		t.Fatalf("system engine changed: %+v", f)
	}
	cfg, err := LoadConfig(cur)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range NewEngineManager(cfg).States() {
		if s.Name == "yt-dlp" && (s.Source != "managed" || !s.Available || s.Path != y.Path) {
			t.Fatalf("engine manager: %+v", s)
		}
	}
}

// A running İndirgen (a 1.0 started by hand, or the service while serve runs
// from a terminal) keeps the old folder: nothing is moved, no backup written.
func TestMigrateDataDirRefusesWhileInUse(t *testing.T) {
	for _, tc := range []struct {
		name          string
		service, port bool
	}{{"port", false, true}, {"service", true, false}} {
		t.Run(tc.name, func(t *testing.T) {
			_, share := migrationHome(t)
			calls := fakeMoveSystem(t, tc.service, tc.port)
			old, cur := filepath.Join(share, "indirgen"), filepath.Join(share, "kaktusdev", "indirgen")
			writeTree(t, old, "config.json")
			_, err := migrateDataDir(cur, false, false)
			if err == nil || !strings.Contains(err.Error(), "stop it first") {
				t.Fatalf("err %v", err)
			}
			if !exists(filepath.Join(old, "config.json")) || exists(cur) || len(backupsIn(t, share)) != 0 || len(*calls) != 0 {
				t.Fatalf("touched: calls %v, backups %v", *calls, backupsIn(t, share))
			}
		})
	}
}

// install stops the running service before the move (it starts it again
// after writing the unit); when the move cannot happen the service is started
// again on the old folder.
func TestMigrateDataDirInstallStopsService(t *testing.T) {
	_, share := migrationHome(t)
	calls := fakeMoveSystem(t, true, false)
	old, cur := filepath.Join(share, "indirgen"), filepath.Join(share, "kaktusdev", "indirgen")
	writeTree(t, old, "config.json")
	if got, err := migrateDataDir(cur, false, true); err != nil || got != cur {
		t.Fatalf("%q %v", got, err)
	}
	if !slices.Equal(*calls, []string{"stop " + serviceName}) || exists(old) {
		t.Fatalf("calls %v", *calls)
	}

	// A hand-started İndirgen still holds the port after the stop.
	_, share = migrationHome(t)
	calls = fakeMoveSystem(t, true, true)
	old, cur = filepath.Join(share, "indirgen"), filepath.Join(share, "kaktusdev", "indirgen")
	writeTree(t, old, "config.json")
	if _, err := migrateDataDir(cur, false, true); err == nil {
		t.Fatal("no error")
	}
	if !slices.Equal(*calls, []string{"stop " + serviceName, "start " + serviceName}) || !exists(filepath.Join(old, "config.json")) {
		t.Fatalf("calls %v", *calls)
	}
}

func TestMigrateDataDirLeavesOthersAlone(t *testing.T) {
	home, share := migrationHome(t)
	old, cur := filepath.Join(share, "indirgen"), filepath.Join(share, "kaktusdev", "indirgen")

	// Both exist: never merged, the new one wins, the old one stays.
	writeTree(t, old, "config.json")
	writeTree(t, cur, "config.json")
	if got, err := migrateDataDir(cur, false, false); err != nil || got != cur {
		t.Fatalf("both: %q %v", got, err)
	}
	if !exists(filepath.Join(old, "config.json")) {
		t.Fatal("old folder touched")
	}

	// A custom folder is never redirected.
	custom := filepath.Join(home, "veri")
	if got, err := migrateDataDir(custom, true, false); err != nil || got != custom {
		t.Fatalf("custom: %q %v", got, err)
	}

	// A folder with the old name but not İndirgen's files is not moved.
	_, share = migrationHome(t)
	old, cur = filepath.Join(share, "indirgen"), filepath.Join(share, "kaktusdev", "indirgen")
	writeTree(t, old, "notes.txt")
	if got, err := migrateDataDir(cur, false, false); err != nil || got != cur {
		t.Fatalf("foreign: %q %v", got, err)
	}
	if !exists(filepath.Join(old, "notes.txt")) || exists(cur) {
		t.Fatal("foreign folder moved")
	}
}

// A failed rename stops with an error, leaves the old folder whole and
// removes its backup: a service restarting on failure must not fill the disk.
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
	for range 2 {
		if _, err := migrateDataDir(cur, false, false); err == nil {
			t.Fatal("no error")
		}
	}
	if !exists(filepath.Join(old, "config.json")) || !exists(filepath.Join(old, "engines", "x")) || exists(cur) {
		t.Fatal("half migrated")
	}
	if b := backupsIn(t, share); len(b) != 0 {
		t.Fatalf("backups left: %v", b)
	}
}

// The other commands look where the data is, without moving anything.
func TestLegacyDataMove(t *testing.T) {
	_, share := migrationHome(t)
	old, cur := filepath.Join(share, "indirgen"), filepath.Join(share, "kaktusdev", "indirgen")
	if to, from := legacyDataMove(old, true); to != old || from != "" {
		t.Fatalf("nothing anywhere: %q %q", to, from)
	}
	writeTree(t, old, "config.json")
	for _, d := range []string{old, cur} {
		if to, from := legacyDataMove(d, d == old); to != cur || from != old {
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
	if _, err := migrateDataDir(defaultDataDir(), false, false); err != nil {
		t.Fatal(err)
	}
	if got := installedConfig(defaultDataDir(), false).dataDir; got != cur {
		t.Fatalf("after the move: %q, want %q", got, cur)
	}
}

// Only serve and install move the folder; token, engines and update use the
// data where it is.
func TestRunConfigMovesOnlyForServeAndInstall(t *testing.T) {
	_, share := migrationHome(t)
	old, cur := filepath.Join(share, "indirgen"), filepath.Join(share, "kaktusdev", "indirgen")
	if err := writeFile(filepath.Join(old, "config.json"), `{"listen": "127.0.0.1:9001"}`, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, cmd := range []string{"token", "engines", "update"} {
		if cfg := runConfig(cmd, defaultDataDir(), false, "", ""); cfg.dataDir != old || cfg.Listen != "127.0.0.1:9001" || exists(cur) {
			t.Fatalf("%s: %q %q", cmd, cfg.dataDir, cfg.Listen)
		}
	}
	if cfg := runConfig("serve", defaultDataDir(), false, "", ""); cfg.dataDir != cur || cfg.Listen != "127.0.0.1:9001" || exists(old) {
		t.Fatalf("serve: %q %q", cfg.dataDir, cfg.Listen)
	}
}
