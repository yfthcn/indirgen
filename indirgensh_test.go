package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// fakeService runs indirgen.sh against fake systemctl, indirgen, xdg-open and
// sleep: the service state lives in a file, every call is logged. The real
// user service is never touched.
type fakeService struct {
	t         *testing.T
	dir, home string
}

func newFakeService(t *testing.T, loaded, active, healthy bool) *fakeService {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("runs indirgen.sh with fake systemctl")
	}
	f := &fakeService{t: t, dir: t.TempDir(), home: t.TempDir()}
	f.write("loaded", map[bool]string{true: "loaded", false: "not-found"}[loaded])
	f.write("active", map[bool]string{true: "yes", false: "no"}[active])
	f.write("healthy", map[bool]string{true: "yes", false: "no"}[healthy])
	f.write("calls", "")
	bin := filepath.Join(f.dir, "bin")
	script := func(dir, name, body string) {
		os.MkdirAll(dir, 0o755)
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\nS="+f.dir+"\n"+body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	script(bin, "systemctl", `echo "systemctl $*" >> $S/calls
case "$*" in
  "--user show -p LoadState --value indirgen.service") cat $S/loaded ;;
  "--user is-active --quiet indirgen.service") [ "$(cat $S/active)" = yes ] ;;
  "--user start indirgen.service"|"--user restart indirgen.service") echo yes > $S/active ;;
  "--user stop indirgen.service") echo no > $S/active ;;
  *) echo "unexpected systemctl $*" >&2; exit 9 ;;
esac
`)
	script(filepath.Join(f.home, ".local", "bin"), "indirgen", `echo "indirgen $*" >> $S/calls
[ "$1" = health ] && [ "$(cat $S/active)" = yes ] && [ "$(cat $S/healthy)" = yes ]
`)
	script(bin, "xdg-open", `echo "xdg-open $*" >> $S/calls`+"\n")
	script(bin, "journalctl", `echo "journalctl $*" >> $S/calls`+"\n")
	script(bin, "sleep", "")
	return f
}

func (f *fakeService) write(name, s string) {
	if err := os.WriteFile(filepath.Join(f.dir, name), []byte(s+"\n"), 0o644); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fakeService) read(name string) string {
	b, _ := os.ReadFile(filepath.Join(f.dir, name))
	return strings.TrimSpace(string(b))
}

func (f *fakeService) run(args ...string) (string, int) {
	cmd := exec.Command("sh", append([]string{"indirgen.sh"}, args...)...)
	cmd.Env = append(os.Environ(), "PATH="+filepath.Join(f.dir, "bin")+":/usr/bin:/bin", "HOME="+f.home)
	out, _ := cmd.CombinedOutput()
	return string(out), cmd.ProcessState.ExitCode()
}

func TestScriptToggles(t *testing.T) {
	f := newFakeService(t, true, false, true)
	if out, code := f.run(); code != 0 || f.read("active") != "yes" || !strings.Contains(f.read("calls"), "indirgen health") {
		t.Fatalf("stopped → start: %d %s\n%s", code, out, f.read("calls"))
	}
	if out, code := f.run(); code != 0 || f.read("active") != "no" {
		t.Fatalf("running → stop: %d %s", code, out)
	}
}

func TestScriptCommands(t *testing.T) {
	f := newFakeService(t, true, false, true)
	if _, code := f.run("status"); code != 3 {
		t.Fatalf("status of a stopped service exits %d, want 3", code)
	}
	if out, code := f.run("stop"); code != 0 || strings.Contains(f.read("calls"), "--user stop") {
		t.Fatalf("stop when stopped: %d %s", code, out)
	}
	if out, code := f.run("start"); code != 0 || f.read("active") != "yes" {
		t.Fatalf("start: %d %s", code, out)
	}
	if out, code := f.run("status"); code != 0 || !strings.Contains(out, "http://127.0.0.1:8899") {
		t.Fatalf("status running: %d %s", code, out)
	}
	if _, code := f.run("restart"); code != 0 || !strings.Contains(f.read("calls"), "systemctl --user restart indirgen.service") {
		t.Fatalf("restart: %d", code)
	}
	if _, code := f.run("open"); code != 0 || !strings.Contains(f.read("calls"), "xdg-open http://127.0.0.1:8899") {
		t.Fatalf("open: %d\n%s", code, f.read("calls"))
	}
	if _, code := f.run("logs"); code != 0 || !strings.Contains(f.read("calls"), "journalctl --user -u indirgen.service -f") {
		t.Fatalf("logs: %d\n%s", code, f.read("calls"))
	}
	if _, code := f.run("stop"); code != 0 || f.read("active") != "no" {
		t.Fatalf("stop: %d", code)
	}
	if out, code := f.run("dance"); code != 2 || !strings.Contains(out, "start|stop|restart|status|open|logs") {
		t.Fatalf("unknown command: %d %s", code, out)
	}
}

// Without the unit nothing is started; the script says how to install.
func TestScriptNotInstalled(t *testing.T) {
	f := newFakeService(t, false, false, true)
	for _, args := range [][]string{nil, {"start"}} {
		out, code := f.run(args...)
		if code == 0 || !strings.Contains(out, "indirgen install") || strings.Contains(f.read("calls"), "--user start") {
			t.Fatalf("%v: %d %s", args, code, out)
		}
	}
}

// Started but never healthy: it says so and fails instead of claiming success.
func TestScriptStartNotHealthy(t *testing.T) {
	f := newFakeService(t, true, false, false)
	out, code := f.run("start")
	if code == 0 || !strings.Contains(out, "yanıt vermiyor") {
		t.Fatalf("%d %s", code, out)
	}
	if n := strings.Count(f.read("calls"), "indirgen health"); n < 2 {
		t.Fatalf("health asked %d times, want polling", n)
	}
}
