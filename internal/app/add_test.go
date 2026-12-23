package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNaoOfereceSegredos(t *testing.T) {
	home := t.TempDir()
	for _, name := range []string{".tmux.conf", ".bashrc", ".netrc", ".bash_history", ".config/gh/hosts.yml", ".config/app/conf"} {
		p := filepath.Join(home, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r := &Repo{Home: home, Output: func(...string) (string, error) { return ".bashrc\n", nil }}
	list, err := r.Unmanaged()
	if err != nil || len(list) != 2 || list[0].Path != ".tmux.conf" || list[1].Path != ".config/app/conf" {
		t.Fatalf("%v %v", list, err)
	}
}
