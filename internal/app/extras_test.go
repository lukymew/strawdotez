package app

import (
	"os"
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

// Novo logo vazio some; salvo, entra na lista e pode ser editado.
func TestLogosProprios(t *testing.T) {
	home := t.TempDir()
	text := ""
	c := &Config{Home: home, Has: func(string) bool { return true },
		Run: func(_ string, args ...string) error { return os.WriteFile(args[0], []byte(text), 0o644) }}
	if name, err := c.NewLogo(); name != "" || err != nil {
		t.Fatal("vazio não fica:", name, err)
	}
	text = "oi\n"
	a, _ := c.NewLogo()
	b, _ := c.NewLogo()
	if a != "meu-1" || b != "meu-2" || c.LogoText(b) != "oi\n" || !c.OwnLogo(a) || c.OwnLogo("straw") {
		t.Fatal(a, b)
	}
	if got := len(c.Options("logo")); got != 3 {
		t.Fatal("meu-1, meu-2 e none:", c.Options("logo"))
	}
	text = ""
	if err := c.EditLogo(a); err != nil || c.OwnLogo(a) {
		t.Fatal("esvaziar apaga o logo:", err)
	}
}
