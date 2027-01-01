package app

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestDesinstalarSoTiraOPrograma(t *testing.T) {
	home := t.TempDir()
	keep := []string{".bashrc", ".local/share/strawdotez/logos/obscure.txt", ".local/share/strawdotez/scripts/meu.sh",
		".local/share/strawdotez/backups/x.tar.gz", ".config/strawdotez/logo.txt"}
	for _, f := range append(slices.Clone(keep), programFiles...) {
		p := filepath.Join(home, f)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte("x"), 0o644)
	}
	u := NewUninstaller(home)
	u.Backups.Now = time.Now
	u.Backups.Files = func() ([]string, error) { return []string{".bashrc"}, nil }
	path, err := u.Backup()
	if err != nil || filepath.Dir(path) != filepath.Join(home, BackupDir) {
		t.Fatal(path, err)
	}
	if err := u.Remove(); err != nil {
		t.Fatal(err)
	}
	for _, f := range programFiles {
		if _, err := os.Stat(filepath.Join(home, f)); err == nil {
			t.Error("ficou:", f)
		}
	}
	if _, err := os.Stat(filepath.Join(home, uninstalledMark)); err != nil {
		t.Error("sem a marca, o apply traz o programa de volta:", err)
	}
	for _, f := range append(keep, strings.TrimPrefix(path, home+"/")) {
		if _, err := os.Stat(filepath.Join(home, f)); err != nil {
			t.Error("sumiu:", f)
		}
	}
}

// O backup feito pelo instalador fica em ~/straw-backup: desinstalar não pode tocar nele.
func TestDesinstalarNaoApagaBackupDoInstalador(t *testing.T) {
	home := t.TempDir()
	saved := []string{"straw-backup/antes-da-instalacao/arquivos/.bashrc", "straw-backup/antes-da-instalacao/lista.txt",
		"straw-backup/antes-da-instalacao/restaurar.sh", "straw-backup/chezmoi.toml.antes"}
	for _, f := range append(slices.Clone(saved), ".bashrc") {
		p := filepath.Join(home, f)
		os.MkdirAll(filepath.Dir(p), 0o700)
		os.WriteFile(p, []byte("original de "+f), 0o600)
	}
	u := NewUninstaller(home)
	u.Backups.Files = func() ([]string, error) { return []string{".bashrc"}, nil }
	// mais cópias que o limite, para a limpeza das antigas rodar
	for i := range Keep + 2 {
		os.WriteFile(filepath.Join(home, ".bashrc"), []byte(strings.Repeat("x", i+1)), 0o600)
		u.Backups.Now = func() time.Time { return time.Date(2027, 1, 1, 0, 0, i, 0, time.Local) }
		if _, err := u.Backup(); err != nil {
			t.Fatal(err)
		}
	}
	if err := u.Remove(); err != nil {
		t.Fatal(err)
	}
	for _, f := range saved {
		if got, err := os.ReadFile(filepath.Join(home, f)); err != nil || string(got) != "original de "+f {
			t.Error("o backup do instalador mudou:", f, err)
		}
	}
}

// Arquivo novo do programa no repositório precisa entrar na lista.
func TestListaDoProgramaCompleta(t *testing.T) {
	root := filepath.Join("..", "..", "dot_local")
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || strings.Contains(p, "logos") {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		name := strings.TrimPrefix(strings.TrimSuffix(filepath.Base(rel), ".tmpl"), "executable_")
		f := filepath.ToSlash(filepath.Join(".local", filepath.Dir(rel), name))
		if !slices.Contains(programFiles, f) {
			t.Error("fora da lista:", f)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
