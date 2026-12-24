package app

import (
	"os"
	"testing"
)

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
