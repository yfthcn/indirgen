package main

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// ---------------------------------------------------------------------------
// One-time move of the data folder from the flat pre-1.1.0 place
// (<XDG data>/indirgen) into the vendor folder (<XDG data>/kaktusdev/indirgen).
// Only serve and install move it; the other commands use it where it is.
// ---------------------------------------------------------------------------

func legacyDataDir() string { return filepath.Join(xdgDataHome(), "indirgen") }

// The system calls of the move; tests replace them.
var (
	migrateSystemctl = systemctl
	legacyPortBusy   = portBusy
	// otherServiceRunning: the user service runs, and not as this process.
	otherServiceRunning = func() bool {
		if !hasSystemdUser() || !serviceActive() {
			return false
		}
		pid, _ := exec.Command("systemctl", "--user", "show", "-p", "MainPID", "--value", serviceName).Output()
		return strings.TrimSpace(string(pid)) != strconv.Itoa(os.Getpid())
	}
)

// legacyDataMove says where the data for dataDir lives: to is the folder to
// use, from the pre-1.1.0 folder still to be moved there ("" if none). Only
// the default folder and the old one (given with -data by a 1.0 service) are
// redirected, and only while the old one is not moved yet; INDIRGEN_DATA
// (given is false: no -data) and a custom folder are used as given. It
// changes nothing.
func legacyDataMove(dataDir string, given bool) (to, from string) {
	if !given && os.Getenv("INDIRGEN_DATA") != "" {
		return dataDir, ""
	}
	cur, old := vendorDataDir(), legacyDataDir()
	if d := filepath.Clean(dataDir); (d == cur || d == old) && !exists(cur) && ownsData(old) {
		return cur, old
	}
	return dataDir, ""
}

// migrateDataDir moves the pre-1.1.0 folder into place with one rename,
// after a backup ZIP next to the new folder, and returns the folder to use.
// A running İndirgen keeps the old folder: install (stopService) stops the
// service first, anything else still running stops the move. When the move
// fails nothing has moved, no backup is left and the error says so.
func migrateDataDir(dataDir string, given, stopService bool) (_ string, err error) {
	to, from := legacyDataMove(dataDir, given)
	if from == "" {
		if old := legacyDataDir(); to == vendorDataDir() && ownsData(old) { // both exist: never merged
			slog.Warn("eski veri klasörü kullanılmıyor (yenisi zaten var); içine bakıp elle sil", "eski", old, "yeni", to)
		}
		return to, nil
	}
	if stopService && otherServiceRunning() {
		if err := migrateSystemctl("stop", serviceName); err != nil {
			return "", fmt.Errorf("veri klasörü taşınmadı, servis durdurulamadı: %w", err)
		}
		defer func() {
			if err != nil { // back on the old folder, as before
				_ = migrateSystemctl("start", serviceName)
			}
		}()
	}
	if legacyPortBusy(PeekConfig(from).Listen) || otherServiceRunning() {
		return "", fmt.Errorf("eski veri klasörü (%s) çalışan bir İndirgen tarafından kullanılıyor: önce çalışan İndirgen'i durdur (servis: systemctl --user stop indirgen, elle açtıysan Ctrl+C), sonra tekrar dene; hiçbir şey taşınmadı", from)
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return "", fmt.Errorf("veri klasörü taşınamadı: %w", err)
	}
	backup := filepath.Join(filepath.Dir(to), "indirgen-yedek-"+time.Now().Format("2006-01-02-150405")+".zip")
	if err := zipDataDir(from, backup); err != nil {
		return "", fmt.Errorf("veri klasörü taşınmadı, yedek yazılamadı (%s): %w", backup, err)
	}
	slog.Info("eski veri klasörünün yedeği yazıldı", "yedek", backup)
	if err := os.Rename(from, to); err != nil {
		_ = os.Remove(backup) // the old folder is whole; a service restarting on failure must not fill the disk
		return "", fmt.Errorf("veri klasörü taşınamadı (%s → %s): %w; eski klasör yerinde duruyor", from, to, err)
	}
	slog.Info("veri klasörü taşındı", "eski", from, "yeni", to)
	if err := moveEngineState(filepath.Join(to, "engines", "state.json"), from, to); err != nil {
		slog.Warn("motor durumu yeni klasöre uyarlanamadı; motorlar yeniden indirilecek", "hata", err)
	}
	moveUnitData(from, to)
	return to, nil
}

// moveEngineState points the absolute folders in the engines' state file
// from the old data folder to the new one.
func moveEngineState(file, from, to string) error {
	raw, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var list []*EngineState
	if err := json.Unmarshal(raw, &list); err != nil {
		return err
	}
	for _, s := range list {
		for _, p := range []*string{&s.Dir, &s.Path, &s.Previous} {
			if *p != "" && isWithin(from, *p) {
				rel, _ := filepath.Rel(from, *p)
				*p = filepath.Join(to, rel)
			}
		}
	}
	raw, err = json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(file, raw, 0o644)
}

// moveUnitData rewrites an installed unit that starts İndirgen on the old
// folder (a 1.0 service) so it names the new one: -data is not redirected
// after this run.
func moveUnitData(from, to string) {
	ip, err := userPaths()
	if err != nil || filepath.Clean(unitDataDir(ip.Unit)) != from {
		return
	}
	if err := writeFile(ip.Unit, unitFile(ip.Bin, to), 0o644); err != nil {
		slog.Warn("servis dosyası yeni veri klasörüne uyarlanamadı; elle: indirgen install", "servis", ip.Unit, "hata", err)
		return
	}
	if err := migrateSystemctl("daemon-reload"); err != nil {
		slog.Warn("servis dosyası güncellendi ama systemd yeniden okumadı; elle: systemctl --user daemon-reload", "hata", err)
		return
	}
	slog.Info("servis dosyası yeni veri klasörüne uyarlandı", "servis", ip.Unit)
}

// migrationBackups are the backup ZIPs the move left next to the new folder.
func migrationBackups() []string {
	b, _ := filepath.Glob(filepath.Join(filepath.Dir(vendorDataDir()), "indirgen-yedek-*.zip"))
	return b
}

// ownsData: dir holds İndirgen's own files, not just the name.
func ownsData(dir string) bool {
	for _, name := range []string{"config.json", "jobs.json"} {
		if st, err := os.Stat(filepath.Join(dir, name)); err == nil && st.Mode().IsRegular() {
			return true
		}
	}
	return false
}

// zipDataDir writes the regular files under dir to a ZIP at dst, without
// engines/, parts/ and temp/: they are large and come back by themselves.
func zipDataDir(dir, dst string) (err error) {
	f, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			_ = os.Remove(dst)
		}
	}()
	zw := zip.NewWriter(f)
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		switch {
		case d.IsDir() && (rel == "engines" || rel == "parts" || rel == "temp"):
			return filepath.SkipDir
		case !d.Type().IsRegular():
			return nil
		}
		w, err := zw.Create(filepath.ToSlash(rel))
		if err != nil {
			return err
		}
		src, err := os.Open(p)
		if err != nil {
			return err
		}
		defer src.Close()
		_, err = io.Copy(w, src)
		return err
	})
	if cerr := zw.Close(); err == nil {
		err = cerr
	}
	return err
}
