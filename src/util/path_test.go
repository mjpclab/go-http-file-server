package util

import (
	"os"
	"testing"
)

func TestHasUrlPrefixDir(t *testing.T) {
	var full, prefix string

	full = "/hello"
	prefix = "/"
	if !HasUrlPrefixDirAccurate(full, prefix) {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/b"
	if !HasUrlPrefixDirAccurate(full, prefix) {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/b/"
	if !HasUrlPrefixDirAccurate(full, prefix) {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/b/c"
	if !HasUrlPrefixDirAccurate(full, prefix) {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/e"
	if HasUrlPrefixDirAccurate(full, prefix) {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/e/"
	if HasUrlPrefixDirAccurate(full, prefix) {
		t.Error(full, prefix)
	}

	full = "/a/b/cd"
	prefix = "/a/b/c"
	if HasUrlPrefixDirAccurate(full, prefix) {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/b/c/"
	if !HasUrlPrefixDirAccurate(full, prefix) {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/b/d"
	if HasUrlPrefixDirAccurate(full, prefix) {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/b/de"
	if HasUrlPrefixDirAccurate(full, prefix) {
		t.Error(full, prefix)
	}
}

func TestHasUrlPrefixDirNoCase(t *testing.T) {
	var full, prefix string

	full = "/hello"
	prefix = "/"
	if !HasUrlPrefixDirNoCase(full, prefix) {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/b"
	if !HasUrlPrefixDirNoCase(full, prefix) {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/A/b"
	if !HasUrlPrefixDirNoCase(full, prefix) {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/b/"
	if !HasUrlPrefixDirNoCase(full, prefix) {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/B/"
	if !HasUrlPrefixDirNoCase(full, prefix) {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/b/c"
	if !HasUrlPrefixDirNoCase(full, prefix) {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/b/C"
	if !HasUrlPrefixDirNoCase(full, prefix) {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/e"
	if HasUrlPrefixDirNoCase(full, prefix) {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/A/e"
	if HasUrlPrefixDirNoCase(full, prefix) {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/e/"
	if HasUrlPrefixDirNoCase(full, prefix) {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/A/E/"
	if HasUrlPrefixDirNoCase(full, prefix) {
		t.Error(full, prefix)
	}

	full = "/a/b/cd"
	prefix = "/a/b/c"
	if HasUrlPrefixDirNoCase(full, prefix) {
		t.Error(full, prefix)
	}

	full = "/a/b/cd"
	prefix = "/a/b/C"
	if HasUrlPrefixDirNoCase(full, prefix) {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/b/c/"
	if !HasUrlPrefixDirNoCase(full, prefix) {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/A/b/C/"
	if !HasUrlPrefixDirNoCase(full, prefix) {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/b/d"
	if HasUrlPrefixDirNoCase(full, prefix) {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/B/d"
	if HasUrlPrefixDirNoCase(full, prefix) {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/b/de"
	if HasUrlPrefixDirNoCase(full, prefix) {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/B/DE"
	if HasUrlPrefixDirNoCase(full, prefix) {
		t.Error(full, prefix)
	}
}

func TestCleanUrlPath(t *testing.T) {
	isWindows := os.PathSeparator == '\\'
	cases := []struct {
		input   string
		posix   string
		windows string
	}{
		{"", "/", "/"},
		{"a/b", "/a/b", "/a/b"},
		{"/a/../../b", "/b", "/b"},
		{"/a/", "/a", "/a"},
		{"/a\\b", "/a\\b", "/a/b"},
		{"/\\..\\..\\Windows\\win.ini", "/\\..\\..\\Windows\\win.ini", "/Windows/win.ini"},
		{"/a\\..\\..\\b\\", "/a\\..\\..\\b\\", "/b"},
	}
	for _, c := range cases {
		expect := c.posix
		if isWindows {
			expect = c.windows
		}
		if actual := CleanUrlPath(c.input); actual != expect {
			t.Errorf("CleanUrlPath(%q) = %q, expect %q", c.input, actual, expect)
		}
	}
}
