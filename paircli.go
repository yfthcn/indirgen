package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// pairResult is what POST /api/pair answers (handlePairCode).
type pairResult struct {
	Expires time.Time  `json:"expires"`
	Short   string     `json:"short"`
	Links   []pairLink `json:"links"`
}

// requestPair asks the İndirgen running on addr for a pairing code. It runs
// on the same machine (in Docker: inside the container), so the request
// comes from loopback or from the address it listens on, which the server
// treats as this computer.
func requestPair(addr string) (pairResult, error) {
	var res pairResult
	base, err := localBase(addr)
	if err != nil {
		return res, err
	}
	req, err := http.NewRequest(http.MethodPost, base+"/api/pair", strings.NewReader("{}"))
	if err != nil {
		return res, err
	}
	req.Header.Set("Content-Type", "application/json")
	c := &http.Client{Timeout: 5 * time.Second}
	resp, err := c.Do(req)
	if err != nil {
		return res, fmt.Errorf("%s adresinde çalışan İndirgen yok (başka adres için -listen): %w", base, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		var e struct{ Error string }
		if json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&e) == nil && e.Error != "" {
			return res, errors.New(e.Error)
		}
		return res, errors.New(resp.Status)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&res); err != nil {
		return res, err
	}
	return res, nil
}

// runPair is "indirgen pair": print the short code, the links and how long
// they last.
func runPair(addr string, out, errw io.Writer) int {
	res, err := requestPair(addr)
	if err != nil {
		fmt.Fprintln(errw, "pair:", err)
		return 1
	}
	fmt.Fprintf(out, "Eşleştirme kodu: %s\n", res.Short)
	fmt.Fprintf(out, "Geçerlilik sonu: %s (%d dakika, tek kullanımlık)\n",
		res.Expires.Local().Format("15:04:05"), int(pairValid/time.Minute))
	if len(res.Links) > 0 {
		fmt.Fprintln(out, "Bağlantı:")
		for _, l := range res.Links {
			fmt.Fprintln(out, "  "+l.URL)
		}
	}
	fmt.Fprintln(out, "Giriş ekranında «Eşleştirme kodu» sekmesine kodu yaz ya da bağlantıyı tarayıcıda aç.")
	return 0
}
