package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestComparaComOAtual(t *testing.T) {
	home := t.TempDir()
	write := func(name, data string) {
		if err := os.WriteFile(filepath.Join(home, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("igual", "a")
	write("mudado", "a")
	write("apagado", "a")
	b := NewBackups(home)
	b.Files = func() ([]string, error) { return []string{"igual", "mudado", "apagado"}, nil }
	if _, err := b.Create(); err != nil {
		t.Fatal(err)
	}
	write("mudado", "b")
	os.Remove(filepath.Join(home, "apagado"))
	list, _ := b.List()
	files, err := b.Contents(list[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]FileState{}
	for _, f := range files {
		got[f.Name] = f.State
	}
	if got["igual"] != Same || got["mudado"] != Changed || got["apagado"] != Missing {
		t.Fatalf("situações erradas: %v", got)
	}
	rows, _, err := b.Read(list[0].ID, "mudado")
	if err != nil || len(rows) != 1 || rows[0].Old != "a" || rows[0].New != "b" {
		t.Fatalf("diferença errada: %+v %v", rows, err)
	}
	if _, text, err := b.Read(list[0].ID, "igual"); err != nil || len(text) != 1 || text[0] != "a" {
		t.Fatalf("conteúdo guardado errado: %q %v", text, err)
	}
}
