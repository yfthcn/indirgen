package main

import (
	"bytes"
	"encoding/json"
	"net"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

// "indirgen pair" inside a container reaches the server over loopback, the
// only way to the first pairing when the host browser arrives from the
// Docker bridge. The code it prints must sign a stranger's browser in with
// settings access.
func TestPairCommandGivesAdminSession(t *testing.T) {
	_, h := testServer(t, "auto", "192.168.1.10:8899")
	ts := httptest.NewServer(h)
	defer ts.Close()
	addr := strings.TrimPrefix(ts.URL, "http://")

	res, err := requestPair(addr)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Short) != 9 || len(res.Links) != 1 || !strings.HasPrefix(res.Links[0].URL, "http://192.168.1.10:8899/pair/") {
		t.Fatalf("pair result: %+v", res)
	}

	const phone = "192.168.1.50:40000"
	if r := call(h, "GET", "/api/session", phone, nil, "", ""); strings.Contains(r.Body.String(), `"admin":true`) {
		t.Fatalf("stranger is admin before pairing: %s", r.Body)
	}
	c := sessionOf(pairPost(h, res.Short, phone, pairOrigin))
	if c == nil {
		t.Fatal("the printed code did not sign the browser in")
	}
	r := call(h, "GET", "/api/session", phone, c, "", "")
	var sess struct{ Authed, Admin bool }
	json.Unmarshal(r.Body.Bytes(), &sess)
	if !sess.Authed || !sess.Admin {
		t.Fatalf("session from the pair command: %s", r.Body)
	}

	var out bytes.Buffer
	if runPair(addr, &out, &out) != 0 || !strings.Contains(out.String(), "/pair/") ||
		!regexp.MustCompile(`: [2-9A-Z]{4}-[2-9A-Z]{4}\n`).MatchString(out.String()) {
		t.Fatalf("runPair output: %s", out.String())
	}
}

// Nothing listens: the command says so and names the address.
func TestPairCommandNoServer(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()
	if _, err := requestPair(addr); err == nil || !strings.Contains(err.Error(), addr) {
		t.Fatalf("closed port: %v", err)
	}
	var out bytes.Buffer
	if runPair(addr, &out, &out) == 0 {
		t.Fatal("closed port reported success")
	}
}

// A refusal from the server (network access off) reaches the user as is.
func TestPairCommandServerRefuses(t *testing.T) {
	_, h := testServer(t, "auto", "127.0.0.1:8899")
	ts := httptest.NewServer(h)
	defer ts.Close()
	_, err := requestPair(strings.TrimPrefix(ts.URL, "http://"))
	if err == nil || !strings.Contains(err.Error(), "ağ erişimi") {
		t.Fatalf("refusal: %v", err)
	}
}

// Listening on one non-loopback address only (a VPN address with Docker host
// network): pair and health on the same machine connect to that address and
// come from it. This needs a real non-loopback address on the test machine;
// a faked LocalAddr would not show that net/http and the kernel really give
// the same address on both ends.
func TestPairCommandOnHostAddress(t *testing.T) {
	var ip string
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && !n.IP.IsLoopback() && !n.IP.IsLinkLocalUnicast() {
			ip = n.IP.String()
			break
		}
	}
	if ip == "" {
		t.Skip("no non-loopback IPv4 address on this machine")
	}
	ln, err := net.Listen("tcp", net.JoinHostPort(ip, "0"))
	if err != nil {
		t.Skip("cannot listen on", ip, err)
	}
	addr := ln.Addr().String()
	_, h := testServer(t, "auto", addr)
	ts := httptest.NewUnstartedServer(h)
	ts.Listener.Close()
	ts.Listener = ln
	ts.Start()
	defer ts.Close()

	res, err := requestPair(addr)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Short) != 9 || len(res.Links) != 1 || !strings.HasPrefix(res.Links[0].URL, "http://"+addr+"/pair/") {
		t.Fatalf("pair result: %+v", res)
	}
	if healthCheck(addr, nil) != 0 {
		t.Fatal("health on the host address failed")
	}
}
