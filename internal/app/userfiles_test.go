package app

import (
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBackupLevaArquivosDoUsuario(t *testing.T) {
	b, put, get := setup(t)
	own := []string{".config/strawdotez/local.sh", ".config/strawdotez/addons/a.sh", "Scripts/meu.sh"}
	for _, f := range own {
		put(f, "original")
	}
	put(uninstalledMark, "")
	if _, err := b.Create(); err != nil {
		t.Fatal(err)
	}
	list, _ := b.List()
	files, err := b.Contents(list[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range files {
		names = append(names, f.Name)
	}
	all := strings.Join(names, " ")
	for _, f := range own {
		if !strings.Contains(all, f) {
			t.Fatal("fora do backup:", f, all)
		}
		put(f, "mudado")
	}
	if strings.Contains(all, uninstalledMark) {
		t.Fatal("a marca de desinstalado não é dado do usuário")
	}
	if err := b.Restore(list[0].ID); err != nil {
		t.Fatal(err)
	}
	for _, f := range own {
		if get(f) != "original" {
			t.Fatal("não voltou:", f)
		}
	}
}

func TestBackupSeguePastaScriptsQueEAtalho(t *testing.T) {
	b, put, _ := setup(t)
	put("guardados/x.sh", "x")
	if err := os.Symlink(filepath.Join(b.Home, "guardados"), filepath.Join(b.Home, "Scripts")); err != nil {
		t.Fatal(err)
	}
	if got, err := userFiles(b.Home); err != nil || len(got) != 1 || got[0] != "Scripts/x.sh" {
		t.Fatal(got, err)
	}
}

// Aleatório não comprime: a cópia passa do que Import aceita.
func big(t *testing.T) string {
	d := make([]byte, maxImport+1<<20)
	if _, err := rand.Read(d); err != nil {
		t.Fatal(err)
	}
	return string(d)
}

func TestExportarGrandeDemaisAvisa(t *testing.T) {
	b, put, _ := setup(t)
	put("Scripts/grande.bin", big(t))
	if _, err := b.Create(); err != nil {
		t.Fatal(err)
	}
	list, _ := b.List()
	to, err := b.Export(list[0].ID)
	if !errors.Is(err, ErrExportPartial) || to == "" {
		t.Fatal(to, err)
	}
	c, cput, _ := setup(t)
	cput(".bashrc", "outro")
	data, err := os.ReadFile(filepath.Join(b.Home, strings.TrimPrefix(to, "~/")))
	if err != nil {
		t.Fatal(err)
	}
	cput(filepath.Base(to), string(data))
	if _, _, err := c.Import(); err != nil {
		t.Fatal("o que foi exportado tem de poder ser importado:", err)
	}

	d, dput, _ := setup(t)
	dput(".bashrc", big(t))
	if _, err := d.Create(); err != nil {
		t.Fatal(err)
	}
	list, _ = d.List()
	if to, err := d.Export(list[0].ID); !errors.Is(err, ErrExportTooBig) || to != "" {
		t.Fatal(to, err)
	}
}
