package checks

import (
	"errors"
	"strings"
	"testing"
)

func TestParseComposeVersion(t *testing.T) {
	for in, want := range map[string][3]int{
		"2.20.0":           {2, 20, 0},
		"v2.19.1":          {2, 19, 1},
		"2.24.6-desktop.1": {2, 24, 6},
		"5.1.4":            {5, 1, 4},
		"2.29.1\n":         {2, 29, 1},
		"v5.0.2":           {5, 0, 2},
		"2.24":             {2, 24, 0},
		"2.20.2-rc.1":      {2, 20, 2},
	} {
		got, ok := ParseComposeVersion(in)
		if !ok || got != want {
			t.Errorf("%q: %v %v, want %v", in, got, ok, want)
		}
	}
	for _, in := range []string{"dev", "", "2", "v2.x.1", "2.20.x"} {
		if _, ok := ParseComposeVersion(in); ok {
			t.Errorf("%q parsed", in)
		}
	}
}

func TestComposeAtLeast(t *testing.T) {
	for _, c := range []struct {
		got  [3]int
		want bool
	}{
		{[3]int{2, 19, 9}, false},
		{[3]int{2, 20, 0}, false},
		{[3]int{2, 20, 1}, false},
		{[3]int{2, 20, 2}, true},
		{[3]int{2, 20, 3}, true},
		{[3]int{2, 21, 0}, true},
		{[3]int{2, 24, 6}, true},
		{[3]int{1, 29, 2}, false},
		{[3]int{3, 0, 0}, true},
		{[3]int{5, 1, 4}, true},
	} {
		if got := ComposeAtLeast(c.got, [3]int{2, 20, 2}); got != c.want {
			t.Errorf("%v: %v, want %v", c.got, got, c.want)
		}
	}
}

func TestFormatComposeVersion(t *testing.T) {
	if got := FormatComposeVersion([3]int{2, 20, 2}); got != "2.20.2" {
		t.Errorf("2.20.2: %q", got)
	}
	if got := FormatComposeVersion([3]int{2, 24, 0}); got != "2.24" {
		t.Errorf("2.24: %q", got)
	}
}

func TestComposePluginResult(t *testing.T) {
	for _, c := range []struct {
		out        string
		ok, warn   bool
		detailHave string
	}{
		{"2.20.0\n", false, false, "v2.20.0 is too old: Versola needs 2.20.2 or newer"},
		{"2.20.1\n", false, false, "v2.20.1 is too old: Versola needs 2.20.2 or newer"},
		{"2.20.2\n", true, false, "v2.20.2"},
		{"v2.19.1\n", false, false, "v2.19.1 is too old: Versola needs 2.20.2 or newer"},
		{"2.24.6-desktop.1\n", true, false, "v2.24.6-desktop.1"},
		{"5.1.4\n", true, false, "v5.1.4"},
		{"1.29.2\n", false, false, "update the Docker Compose plugin"},
		{"dev\n", true, true, "version not recognised; Versola needs 2.20.2 or newer"},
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
