package main

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func fakeIfaces(t *testing.T, def string, list ...netIface) {
	t.Helper()
	oldList, oldDef := listIfaces, defaultRouteIface
	listIfaces = func() []netIface { return list }
	defaultRouteIface = func() string { return def }
	t.Cleanup(func() { listIfaces, defaultRouteIface = oldList, oldDef })
}

func iface(name string, ips ...string) netIface {
	f := netIface{Name: name}
	for _, s := range ips {
		f.Addrs = append(f.Addrs, net.ParseIP(s))
	}
	return f
}

func TestLanURLsSkipVirtualPutDefaultFirst(t *testing.T) {
	fakeIfaces(t, "wlo1",
		iface("lo", "127.0.0.1", "::1"),
		iface("docker0", "172.17.0.1"),
		iface("virbr0", "192.168.122.1"),
		iface("br-183d32953d24", "172.18.0.1"),
		iface("veth1a2b3c", "172.17.0.5"),
		iface("vnet0", "192.168.122.10"),
		iface("cni0", "10.88.0.1"),
		iface("flannel.1", "10.244.0.0"),
		iface("podman0", "10.89.0.1"),
		iface("enp3s0", "10.0.0.5", "fe80::1"),
		iface("tailscale0", "100.101.102.103"), // VPN: a real way in
		iface("wg0", "10.8.0.2"),
		iface("wlo1", "192.168.1.20"),
		iface("eth9", "203.0.113.7"), // public: never offered
	)
	got := lanURLs("8899")
	want := []string{"http://192.168.1.20:8899", "http://10.0.0.5:8899", "http://100.101.102.103:8899", "http://10.8.0.2:8899"}
	if !slices.Equal(got, want) {
		t.Fatalf("got  %v\nwant %v", got, want)
	}
}

// Only bridges on the machine (a container host): better something than nothing.
func TestLanURLsFallBackToBridges(t *testing.T) {
	fakeIfaces(t, "", iface("docker0", "172.17.0.1"), iface("virbr0", "192.168.122.1"), iface("eth9", "203.0.113.7"))
	if got := lanURLs("8899"); !slices.Equal(got, []string{"http://172.17.0.1:8899", "http://192.168.122.1:8899"}) {
		t.Fatalf("%v", got)
	}
	fakeIfaces(t, "")
	if got := lanURLs("8899"); got == nil || len(got) != 0 {
		t.Fatalf("no addresses: %#v (want an empty list for JSON)", got)
	}
}

func TestLanURLsWithoutDefaultRouteKeepOrder(t *testing.T) {
	fakeIfaces(t, "", iface("wg0", "10.8.0.2"), iface("wlo1", "192.168.1.20"))
	if got := lanURLs("8899"); !slices.Equal(got, []string{"http://10.8.0.2:8899", "http://192.168.1.20:8899"}) {
		t.Fatalf("%v", got)
	}
}

func TestParseDefaultRoute(t *testing.T) {
	const table = "Iface\tDestination\tGateway \tFlags\tRefCnt\tUse\tMetric\tMask\t\tMTU\tWindow\tIRTT\n" +
		"wlo1\t00000000\t0101A8C0\t0003\t0\t0\t600\t00000000\t0\t0\t0\n" +
		"docker0\t000011AC\t00000000\t0001\t0\t0\t0\t0000FFFF\t0\t0\t0\n" +
		"enp3s0\t00000000\t0100000A\t0003\t0\t0\t100\t00000000\t0\t0\t0\n" + // lower metric wins
		"wg0\t00000000\t00000000\t0000\t0\t0\t50\t00000000\t0\t0\t0\n" // not up: ignored
	if got := parseDefaultRoute(strings.NewReader(table)); got != "enp3s0" {
		t.Fatalf("got %q", got)
	}
	if got := parseDefaultRoute(strings.NewReader("Iface\tDestination\n")); got != "" {
		t.Fatalf("no default route: %q", got)
	}
}

// A reverse proxy on this computer connects from 127.0.0.1: any proxy header
// means the real client is somewhere else and needs the token.
func TestIsLocalSeesProxies(t *testing.T) {
	req := func(h, v string) *http.Request {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = "127.0.0.1:5555"
		if h != "" {
			r.Header.Set(h, v)
		}
		return r
	}
	if !isLocal(req("", "")) {
		t.Fatal("plain loopback request not local")
	}
	for _, h := range []string{"X-Forwarded-For", "Forwarded", "Cf-Connecting-Ip", "X-Real-Ip", "X-Forwarded-Host", "X-Forwarded-Proto", "Via"} {
		if isLocal(req(h, "1.2.3.4")) {
			t.Errorf("%s: proxied request taken as local", h)
		}
	}
}

// Go listens on [::] for "0.0.0.0" (dual-stack): network access must stay on
// IPv4, the addresses the UI shows, and not open a global IPv6 address.
func TestLANListenIsIPv4Only(t *testing.T) {
	if l6, err := net.Listen("tcp6", "[::1]:0"); err != nil {
		t.Skip("no IPv6 loopback")
	} else {
		l6.Close()
	}
	addr := "0.0.0.0:0"
	ln, err := net.Listen(listenNetwork(addr), addr)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port
	if c, err := net.Dial("tcp6", net.JoinHostPort("::1", strconv.Itoa(port))); err == nil {
		c.Close()
		t.Fatal("LAN mode also listens on IPv6")
	}
	c, err := net.Dial("tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if err != nil {
		t.Fatal("IPv4 not reachable:", err)
	}
	c.Close()
}

// İndirgen bound to a VPN address only (Docker host network, listen
// 10.0.0.1:8899): "indirgen pair" on the same machine connects from
// 10.0.0.1 to 10.0.0.1. Same address on both ends means this machine.
func TestIsLocalSameHostAddress(t *testing.T) {
	req := func(remote, h string) *http.Request {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = remote
		r = r.WithContext(context.WithValue(r.Context(), http.LocalAddrContextKey,
			&net.TCPAddr{IP: net.ParseIP("10.0.0.1"), Port: 8899}))
		if h != "" {
			r.Header.Set(h, "1.2.3.4")
		}
		return r
	}
	if !isLocal(req("10.0.0.1:5555", "")) {
		t.Fatal("same-host request on the VPN address not local")
	}
	if isLocal(req("10.0.0.2:5555", "")) {
		t.Fatal("another VPN peer taken as local")
	}
	if isLocal(req("10.0.0.1:5555", "X-Forwarded-For")) {
		t.Fatal("proxied same-host request taken as local")
	}
}
