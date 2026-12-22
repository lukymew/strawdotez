package app

import "testing"

func TestCloneTarget(t *testing.T) {
	if got := CloneTarget("/h", "https://github.com/a/b.git"); got != "/h/Projects/b" {
		t.Fatal(got)
	}
	for _, bad := range []string{"", "--upload-pack=x", "http://github.com/a/b", "https://github.com/a/..", "https://github.com/a/b;rm"} {
		if CloneTarget("/h", bad) != "" {
			t.Fatal("aceitou", bad)
		}
	}
}

func TestValidRepo(t *testing.T) {
	for url, want := range map[string]bool{
		"https://github.com/a/b": true, "https://github.com/a-1/b.c_d": true,
		"https://github.com/-a/b": false, "https://github.com/a.b/c": false, "https://github.com/a_b/c": false,
		"https://github.com/a": false, "https://github.com/a/": false, "https://github.com//b": false,
		"https://github.com/a/b/c": false, "https://github.com/a/é": false, "https://github.com/a/b\n": false,
		"https://evil.com/a/b": false,
	} {
		if validRepo(url) != want {
			t.Errorf("%q: esperava %v", url, want)
		}
	}
}
