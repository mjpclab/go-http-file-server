package serverHandler

import "testing"

func TestGetPathEntries(t *testing.T) {
	var result []pathEntry

	result, _ = getPathEntries("./", "/", true)
	if len(result) != 1 {
		t.Errorf("%#v\n", result)
	}
	if result[0].Path != "./" || result[0].Name != "/" {
		t.Error(result[0])
	}

	result, _ = getPathEntries("./", "/a/b/c", false)
	if len(result) != 4 {
		t.Error(len(result))
	}
	if result[0].Path != "../../" || result[0].Name != "/" {
		t.Error(result[0])
	}
	if result[1].Path != "../" || result[1].Name != "a" {
		t.Error(result[1])
	}
	if result[2].Path != "./" || result[2].Name != "b" {
		t.Error(result[2])
	}
	if result[3].Path != "./c" || result[3].Name != "c" {
		t.Error(result[3])
	}

	result, _ = getPathEntries("./", "/a/b/c", true)
	if len(result) != 4 {
		t.Error(len(result))
	}
	if result[0].Path != "../../../" || result[0].Name != "/" {
		t.Error(result[0])
	}
	if result[1].Path != "../../" || result[1].Name != "a" {
		t.Error(result[1])
	}
	if result[2].Path != "../" || result[2].Name != "b" {
		t.Error(result[2])
	}
	if result[3].Path != "./" || result[3].Name != "c" {
		t.Error(result[3])
	}

	result, _ = getPathEntries("./foo", "/", true)
	if len(result) != 1 {
		t.Error(len(result))
	}
	if result[0].Path != "./foo" || result[0].Name != "/" {
		t.Error(result[0])
	}
}

func TestGetPathEntriesEscapeLastSegment(t *testing.T) {
	result, _ := getPathEntries("./", "/a/q?d e", false)
	if last := result[len(result)-1]; last.Path != "./q%3Fd%20e" || last.Name != "q?d e" {
		t.Error(last)
	}
}

func TestGetCurrDirRelPath(t *testing.T) {
	cases := []struct {
		reqPath, prefixReqPath, expect string
	}{
		{"/", "/", "./"},
		{"/", "/prefix/", "./"},
		{"/", "/prefix", "./prefix/"},
		{"/", "/pre fix?", "./pre%20fix%3F/"},
		{"/a", "/prefix/a", "./"},
	}
	for _, c := range cases {
		if result := getCurrDirRelPath(c.reqPath, c.prefixReqPath); result != c.expect {
			t.Errorf("%q %q: got %q, expect %q", c.reqPath, c.prefixReqPath, result, c.expect)
		}
	}
}

func TestGetSubItemPrefix(t *testing.T) {
	cases := []struct {
		requestPath string
		tailSlash   bool
		expect      string
	}{
		{"/a/", true, "./"},
		{"/a/b", false, "./b/"},
		{"/a/q?d", false, "./q%3Fd/"},
		{"/a/sub dir", false, "./sub%20dir/"},
		{"/a/100%", false, "./100%25/"},
	}
	for _, c := range cases {
		if result := getSubItemPrefix("./", c.requestPath, c.tailSlash); result != c.expect {
			t.Errorf("%q %v: got %q, expect %q", c.requestPath, c.tailSlash, result, c.expect)
		}
	}
}
