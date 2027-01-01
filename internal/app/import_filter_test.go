package app

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func exported(t *testing.T, home string, entries []entry) {
	t.Helper()
	var buf bytes.Buffer
	if err := write(&buf, entries); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, exportPrefix+"x"+suffix), buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
}

func file(name, data string) entry { return entry{name: name, mode: 0o600, data: []byte(data)} }

// Só entra o que um backup deve ter; o resto é ignorado e contado.
func TestImportarSoOEsperado(t *testing.T) {
	b, put, get := setup(t)
	exported(t, b.Home, []entry{
		file(".bashrc", "de fora"),
		file(".termux/colors.properties", "cores"), // tema diferente: não está na lista do chezmoi
		file(".config/strawdotez/local.sh", "rm -rf ~"),
		file("Scripts/x.sh", "x"),
		file(".ssh/authorized_keys", "chave"),
		file("./.bashrc", "outro nome para o mesmo"),
		{name: ".termux/termux.properties", link: "/data/data/x"},
	})
	from, skipped, err := b.Import()
	if err != nil || skipped != 5 || from == "" {
		t.Fatal(from, skipped, err)
	}
	list, _ := b.List()
	if err := b.Restore(list[0].ID); err != nil {
		t.Fatal(err)
	}
	if get(".bashrc") != "de fora" || get(".termux/colors.properties") != "cores" {
		t.Fatal("o que é do backup tem de voltar")
	}
	for _, f := range []string{".config/strawdotez/local.sh", "Scripts/x.sh", ".ssh/authorized_keys"} {
		if _, err := os.Lstat(filepath.Join(b.Home, f)); err == nil {
			t.Error("não deveria existir:", f)
		}
	}
	if fi, _ := os.Lstat(filepath.Join(b.Home, ".termux/termux.properties")); fi.Mode()&os.ModeSymlink != 0 {
		t.Error("atalho de fora foi criado")
	}
	put(".bashrc", "um")

	// nada aproveitável: não cria cópia
	c, _, _ := setup(t)
	exported(t, c.Home, []entry{file("Scripts/x.sh", "x")})
	if _, _, err := c.Import(); err == nil {
		t.Fatal("deveria recusar")
	}
	if list, _ := c.List(); len(list) != 0 {
		t.Fatal(list)
	}
}

// Do chezmoi.toml de fora só as escolhas; alvo, aparelho e o resto ficam os daqui.
func TestImportarChezmoiToml(t *testing.T) {
	b, put, get := setup(t)
	const mine = "[data]\n    target = \"termux\"\n    device = \"cell\"\n    theme = \"default\"\n[edit]\n    command = \"micro\"\n"
	put(configFile, mine)
	exported(t, b.Home, []entry{file(configFile, "[hooks.apply.pre]\n    command = \"sh\"\n[data]\n"+
		"    target = \"debian\"\n    device = \"tablet\"\n    theme = \"nord\"\n    banner = false\n"+
		"    name = \"Ana & Cia\"\n    logo = \"x$(rm)\"\n    inventada = \"1\"\n[edit]\n    command = \"mal\"\n")})
	if _, skipped, err := b.Import(); err != nil || skipped != 0 {
		t.Fatal(skipped, err)
	}
	list, _ := b.List()
	if err := b.Restore(list[0].ID); err != nil {
		t.Fatal(err)
	}
	got := get(configFile)
	for _, want := range []string{`target = "termux"`, `device = "cell"`, `theme = "nord"`, "banner = false", `name = "Ana & Cia"`, `command = "micro"`} {
		if !strings.Contains(got, want) {
			t.Error("faltou", want, "\n", got)
		}
	}
	for _, bad := range []string{"hooks", "mal", "debian", "tablet", "inventada", "$(rm)"} {
		if strings.Contains(got, bad) {
			t.Error("entrou", bad, "\n", got)
		}
	}
}
