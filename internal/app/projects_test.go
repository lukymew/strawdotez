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
