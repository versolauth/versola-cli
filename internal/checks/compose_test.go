package checks

import (
	"errors"
	"strings"
	"testing"
)

func TestParseComposeVersion(t *testing.T) {
	for in, want := range map[string][2]int{
		"2.20.0":           {2, 20},
		"v2.19.1":          {2, 19},
		"2.24.6-desktop.1": {2, 24},
		"5.1.4":            {5, 1},
		"2.29.1\n":         {2, 29},
		"v5.0.2":           {5, 0},
		"2.24":             {2, 24},
	} {
		maj, min, ok := ParseComposeVersion(in)
		if !ok || maj != want[0] || min != want[1] {
			t.Errorf("%q: %d.%d %v", in, maj, min, ok)
		}
	}
	for _, in := range []string{"dev", "", "2", "v2.x.1"} {
		if _, _, ok := ParseComposeVersion(in); ok {
			t.Errorf("%q parsed", in)
		}
	}
}

func TestComposeAtLeast(t *testing.T) {
	for _, c := range []struct {
		major, minor int
		want         bool
	}{
		{2, 19, false}, {2, 20, true}, {2, 24, true}, {1, 29, false}, {3, 0, true}, {5, 1, true},
	} {
		if got := ComposeAtLeast(c.major, c.minor, [2]int{2, 20}); got != c.want {
			t.Errorf("%d.%d: %v, want %v", c.major, c.minor, got, c.want)
		}
	}
}

func TestComposePluginResult(t *testing.T) {
	for _, c := range []struct {
		out        string
		ok, warn   bool
		detailHave string
	}{
		{"2.20.0\n", true, false, "v2.20.0"},
		{"v2.19.1\n", false, false, "v2.19.1 is too old: Versola needs 2.20 or newer"},
		{"2.24.6-desktop.1\n", true, false, "v2.24.6-desktop.1"},
		{"5.1.4\n", true, false, "v5.1.4"},
		{"1.29.2\n", false, false, "update the Docker Compose plugin"},
		{"dev\n", true, true, "version not recognised"},
		{"WARNING: Error loading config file: /root/.docker/config.json: permission denied\n2.19.1\n", false, false, "v2.19.1 is too old"},
		{"WARNING: something\r\n2.29.1\r\n", true, false, "v2.29.1"},
	} {
		r := composePluginResult(c.out, nil)
		if r.OK != c.ok || r.Warn != c.warn || !strings.Contains(r.Detail, c.detailHave) {
			t.Errorf("%q: %+v", c.out, r)
		}
	}
	if r := composePluginResult("", errors.New("exit status 1")); r.OK || !strings.Contains(r.Detail, "not found") {
		t.Errorf("missing plugin: %+v", r)
	}
}
