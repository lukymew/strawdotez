package data

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadAndMessage(t *testing.T) {
	p := filepath.Join(t.TempDir(), "straw.json")
	os.WriteFile(p, []byte(`{"lang":"pt","msg":{"hi":"oi %s"},"modules":[{"id":"dev","packages":{"termux":["clang"]}}]}`), 0o600)
	d, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if got := d.M("hi", "ana"); got != "oi ana" {
		t.Errorf("M = %q", got)
	}
	if got := d.M("falta"); got != "falta" {
		t.Errorf("chave ausente deve voltar a própria chave, veio %q", got)
	}
	if got := d.Modules[0].Pkgs("termux"); len(got) != 1 || got[0] != "clang" {
		t.Errorf("Pkgs = %v", got)
	}
	if got := d.Modules[0].Pkgs("apt"); len(got) != 0 {
		t.Errorf("apt deveria vir vazio, veio %v", got)
	}
}

func TestLoadErrors(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "nao-existe.json")); err == nil {
		t.Error("esperava erro de arquivo ausente")
	}
	p := filepath.Join(t.TempDir(), "x.json")
	os.WriteFile(p, []byte("{quebrado"), 0o600)
	if _, err := Load(p); err == nil {
		t.Error("esperava erro de JSON inválido")
	}
}

func TestEnv(t *testing.T) {
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	termux := map[string]string{"PREFIX": "/data/data/com.termux/files/usr"}
	cases := []struct {
		name       string
		d          Data
		env        map[string]string
		key, shown string
	}{
		{"override", Data{Target: "debian"}, map[string]string{"STRAW_ENV": "apk"}, "apk", "apk"},
		{"termux", Data{Target: "termux"}, nil, "termux", "Termux"},
		{"debian", Data{Target: "debian", OS: "ubuntu"}, nil, "apt", "ubuntu"},
		{"alpine sem ID", Data{Target: "alpine"}, nil, "apk", "alpine"},
		{"json antigo no Termux", Data{}, termux, "termux", "Termux"},
		{"json antigo fora do Termux", Data{}, nil, "", ""},
	}
	for _, c := range cases {
		if got := c.d.Env(env(c.env)); got.Key != c.key || got.Name != c.shown {
			t.Errorf("%s: veio %+v, esperava %q %q", c.name, got, c.key, c.shown)
		}
	}
}
