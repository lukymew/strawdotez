package app

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func setup(t *testing.T) (*Backups, func(string, string), func(string) string) {
	home := t.TempDir()
	now := time.Date(2026, 1, 1, 10, 0, 0, 0, time.Local)
	b := &Backups{Home: home, Dir: filepath.Join(home, "bk"),
		Files: func() ([]string, error) { return []string{".bashrc", ".termux/termux.properties", "nao-existe"}, nil },
		Now:   func() time.Time { now = now.Add(time.Second); return now }}
	put := func(n, s string) {
		p := filepath.Join(home, n)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	get := func(n string) string { s, _ := os.ReadFile(filepath.Join(home, n)); return string(s) }
	put(".bashrc", "um")
	put(".termux/termux.properties", "a")
	return b, put, get
}

func TestCriaERestaura(t *testing.T) {
	b, put, get := setup(t)
	if ok, err := b.Create(); !ok || err != nil {
		t.Fatal(ok, err)
	}
	if ok, _ := b.Create(); ok {
		t.Fatal("sem mudança não cria outro")
	}
	list, _ := b.List()
	if len(list) != 1 || list[0].Files != 2 {
		t.Fatalf("%+v", list)
	}
	put(".bashrc", "dois")
	os.Remove(filepath.Join(b.Home, ".termux/termux.properties"))
	if err := b.Restore(list[0].ID); err != nil {
		t.Fatal(err)
	}
	if get(".bashrc") != "um" || get(".termux/termux.properties") != "a" {
		t.Fatalf("não restaurou: %q %q", get(".bashrc"), get(".termux/termux.properties"))
	}
	// o estado de antes da restauração foi guardado e dá para voltar
	list, _ = b.List()
	if len(list) != 2 {
		t.Fatalf("%+v", list)
	}
	if err := b.Restore(list[0].ID); err != nil || get(".bashrc") != "dois" {
		t.Fatal(err, get(".bashrc"))
	}
}

func TestLimiteECaminhos(t *testing.T) {
	b, put, _ := setup(t)
	for i := 0; i < Keep+3; i++ {
		put(".bashrc", string(rune('a'+i)))
		if _, err := b.Create(); err != nil {
			t.Fatal(err)
		}
	}
	if list, _ := b.List(); len(list) != Keep {
		t.Fatalf("esperava %d, veio %d", Keep, len(list))
	}
	b.Files = func() ([]string, error) { return []string{"../fora"}, nil }
	if _, err := b.Create(); err == nil {
		t.Fatal("caminho fora do HOME deveria falhar")
	}
}

func TestRemoveSoApagaDaLista(t *testing.T) {
	home := t.TempDir()
	b := &Backups{Home: home, Dir: filepath.Join(home, "bkp"), Now: time.Now,
		Files: func() ([]string, error) { return []string{"a"}, nil }}
	os.WriteFile(filepath.Join(home, "a"), []byte("1"), 0o644)
	if _, err := b.Create(); err != nil {
		t.Fatal(err)
	}
	if b.Remove("../a") == nil {
		t.Fatal("só o que está na lista pode ser apagado")
	}
	list, _ := b.List()
	if len(list) != 1 || b.Remove(list[0].ID) != nil {
		t.Fatal("deveria apagar:", list)
	}
	if list, _ = b.List(); len(list) != 0 {
		t.Fatal("continua na lista")
	}
}
