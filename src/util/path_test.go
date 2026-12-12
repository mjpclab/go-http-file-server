package util

import (
	"os"
	"testing"
)

func TestHasUrlPrefixDir(t *testing.T) {
	var full, prefix string

	full = "/a/b/c"
	prefix = "/a/b"
	if !HasUrlPrefixDir(full, prefix) {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/b/"
	if !HasUrlPrefixDir(full, prefix) {
		t.Error(full, prefix)
	}

	full = "/a/b/cd"
	prefix = "/a/b/c"
	if HasUrlPrefixDir(full, prefix) {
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
