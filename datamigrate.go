package main

import (
	"archive/zip"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"time"
)

// ---------------------------------------------------------------------------
// One-time move of the data folder from the flat pre-1.1.0 place
// (<XDG data>/indirgen) into the vendor folder (<XDG data>/kaktusdev/indirgen).
// Remove in 1.3.0.
// ---------------------------------------------------------------------------

func legacyDataDir() string { return filepath.Join(xdgDataHome(), "indirgen") }

// legacyDataMove says where the data for dataDir lives: to is the folder to
// use, from the pre-1.1.0 folder still to be moved there ("" if none). Only
// the default folder and the old one (passed by a 1.0 service with -data)
// are redirected; a custom folder is used as given. It changes nothing.
func legacyDataMove(dataDir string) (to, from string) {
	cur, old := vendorDataDir(), legacyDataDir()
	if d := filepath.Clean(dataDir); d != cur && d != old {
		return dataDir, ""
	}
	if !exists(cur) && ownsData(old) {
		return cur, old
	}
	return cur, ""
}

// migrateDataDir moves the pre-1.1.0 folder into place with one rename,
// after a backup ZIP next to the new folder, and returns the folder to use.
// When the rename fails nothing has moved and the error says so.
func migrateDataDir(dataDir string) (string, error) {
	to, from := legacyDataMove(dataDir)
	if from == "" {
		if old := legacyDataDir(); to == vendorDataDir() && ownsData(old) { // both exist: never merged
			slog.Warn("eski veri klasörü kullanılmıyor (yenisi zaten var); içine bakıp elle sil", "eski", old, "yeni", to)
		}
		return to, nil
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
		return "", fmt.Errorf("veri klasörü taşınamadı (%s → %s): %w; eski klasör yerinde duruyor, yedek: %s", from, to, err, backup)
	}
	slog.Info("veri klasörü taşındı", "eski", from, "yeni", to)
	return to, nil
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
