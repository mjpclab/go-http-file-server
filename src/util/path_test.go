package util

import (
	"os"
	"testing"
)

func TestHasPrefixDirAccurate(t *testing.T) {
	var full, prefix string

	full = "/hello"
	prefix = "/"
	if !hasPrefixDirAccurate(full, prefix, '/') {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/b"
	if !hasPrefixDirAccurate(full, prefix, '/') {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/b/"
	if !hasPrefixDirAccurate(full, prefix, '/') {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/b/c"
	if !hasPrefixDirAccurate(full, prefix, '/') {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/e"
	if hasPrefixDirAccurate(full, prefix, '/') {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/e/"
	if hasPrefixDirAccurate(full, prefix, '/') {
		t.Error(full, prefix)
	}

	full = "/a/b/cd"
	prefix = "/a/b/c"
	if hasPrefixDirAccurate(full, prefix, '/') {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/b/c/"
	if !hasPrefixDirAccurate(full, prefix, '/') {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/b/d"
	if hasPrefixDirAccurate(full, prefix, '/') {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/b/de"
	if hasPrefixDirAccurate(full, prefix, '/') {
		t.Error(full, prefix)
	}
}

func TestHasPrefixDirNoCase(t *testing.T) {
	var full, prefix string

	full = "/hello"
	prefix = "/"
	if !hasPrefixDirNoCase(full, prefix, '/') {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/b"
	if !hasPrefixDirNoCase(full, prefix, '/') {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/A/b"
	if !hasPrefixDirNoCase(full, prefix, '/') {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/b/"
	if !hasPrefixDirNoCase(full, prefix, '/') {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/B/"
	if !hasPrefixDirNoCase(full, prefix, '/') {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/b/c"
	if !hasPrefixDirNoCase(full, prefix, '/') {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/b/C"
	if !hasPrefixDirNoCase(full, prefix, '/') {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/e"
	if hasPrefixDirNoCase(full, prefix, '/') {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/A/e"
	if hasPrefixDirNoCase(full, prefix, '/') {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/e/"
	if hasPrefixDirNoCase(full, prefix, '/') {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/A/E/"
	if hasPrefixDirNoCase(full, prefix, '/') {
		t.Error(full, prefix)
	}

	full = "/a/b/cd"
	prefix = "/a/b/c"
	if hasPrefixDirNoCase(full, prefix, '/') {
		t.Error(full, prefix)
	}

	full = "/a/b/cd"
	prefix = "/a/b/C"
	if hasPrefixDirNoCase(full, prefix, '/') {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/b/c/"
	if !hasPrefixDirNoCase(full, prefix, '/') {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/A/b/C/"
	if !hasPrefixDirNoCase(full, prefix, '/') {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/b/d"
	if hasPrefixDirNoCase(full, prefix, '/') {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/B/d"
	if hasPrefixDirNoCase(full, prefix, '/') {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/b/de"
	if hasPrefixDirNoCase(full, prefix, '/') {
		t.Error(full, prefix)
	}

	full = "/a/b/c"
	prefix = "/a/B/DE"
	if hasPrefixDirNoCase(full, prefix, '/') {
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
