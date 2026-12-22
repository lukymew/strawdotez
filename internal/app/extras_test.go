package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSSHKeyNaoTrocaAQueExiste(t *testing.T) {
	home := t.TempDir()
	ran := 0
	c := &Config{Home: home, Has: func(string) bool { return true },
		Run: func(name string, args ...string) error {
			ran++
			return os.WriteFile(args[len(args)-1]+".pub", []byte("ssh-ed25519 AAA eu\n"), 0o644)
		}}
	for range 2 {
		if key, err := c.SSHKey(); err != nil || key != "ssh-ed25519 AAA eu" {
			t.Fatal(key, err)
		}
	}
	if ran != 1 {
		t.Fatal("o ssh-keygen só deveria rodar sem chave:", ran)
	}
}

func TestCoresELogo(t *testing.T) {
	home := t.TempDir()
	os.MkdirAll(filepath.Join(home, ".termux"), 0o755)
	os.WriteFile(filepath.Join(home, ".termux", "colors.properties"), []byte("# x=1\nbackground=#000000\ncolor1 = #ff0000\n"), 0o644)
	var opened string
	c := &Config{Home: home, Has: func(p string) bool { return p == "nano" },
		Run: func(name string, args ...string) error { opened = name + " " + args[0]; return nil }}
	if got := c.Colors(); len(got) != 2 || got["color1"] != "#ff0000" {
		t.Fatal(got)
	}
	t.Setenv("EDITOR", "")
	own := filepath.Join(home, ".config", "strawdotez", "logo.txt")
	if err := c.EditLogo(); err != nil || opened != "nano "+own {
		t.Fatal(opened, err)
	}
	os.WriteFile(own, []byte("meu"), 0o644)
	c.EditLogo()
	if b, _ := os.ReadFile(own); string(b) != "meu" {
		t.Fatal("o logo próprio não pode ser sobrescrito")
	}
}
