package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// A cópia feita pelo `straw config` em bash tem de aparecer e restaurar no menu.
func TestMenuLeBackupDoBash(t *testing.T) {
	b, put, get := setup(t)
	put(".config/strawdotez/local.sh", "original")
	put("Scripts/meu script.sh", "original")
	stub := t.TempDir()
	os.WriteFile(filepath.Join(stub, "chezmoi"), []byte("#!/bin/sh\necho .bashrc\n"), 0o755)
	straw, err := filepath.Abs("../../dot_local/bin/executable_straw")
	if err != nil {
		t.Fatal(err)
	}
	// carrega as funções sem rodar o comando
	c := exec.Command("bash", "-c", `source <(sed '/^case "${1:-}"/,$d' "$1"); cfg_backup`, "-", straw)
	c.Env = append(os.Environ(), "HOME="+b.Home, "STRAW_ENV=termux", "STRAW_DIR="+stub, "PATH="+stub+":"+os.Getenv("PATH"))
	os.WriteFile(filepath.Join(stub, "messages.sh"), nil, 0o644)
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	b.Dir = filepath.Join(b.Home, ".local/share/strawdotez/backups")
	list, err := b.List()
	if err != nil || len(list) != 1 || list[0].Files != 3 {
		t.Fatal(list, err)
	}
	put("Scripts/meu script.sh", "mudado")
	if err := b.Restore(list[0].ID); err != nil {
		t.Fatal(err)
	}
	if get("Scripts/meu script.sh") != "original" || get(".config/strawdotez/local.sh") != "original" {
		t.Fatal("não voltou")
	}
}
