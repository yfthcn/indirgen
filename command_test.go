package main

import (
	"slices"
	"testing"
)

func TestSplitCommand(t *testing.T) {
	cases := []struct {
		args     []string
		wantCmd  string
		wantRest []string
	}{
		{nil, "serve", nil},
		{[]string{"version"}, "version", []string{}},
		{[]string{"--version"}, "version", []string{}},
		{[]string{"-version"}, "version", []string{}},
		{[]string{"-v"}, "version", []string{}},
		{[]string{"--help"}, "help", []string{}},
		{[]string{"-h"}, "help", []string{}},
		{[]string{"-listen", ":1"}, "serve", []string{"-listen", ":1"}},
		{[]string{"install", "-no-linger"}, "install", []string{"-no-linger"}},
	}
	for _, c := range cases {
		cmd, rest := splitCommand(c.args)
		if cmd != c.wantCmd || !slices.Equal(rest, c.wantRest) {
			t.Errorf("splitCommand(%q) = %q, %q; want %q, %q", c.args, cmd, rest, c.wantCmd, c.wantRest)
		}
	}
}
