package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCoresDoTema(t *testing.T) {
	c := &Config{Home: t.TempDir()}
	if c.ThemeColors("nord") != nil {
		t.Fatal("sem o arquivo não há cores")
	}
	if err := os.MkdirAll(c.share(), 0o755); err != nil {
		t.Fatal(err)
	}
	data := "default\tbackground=#000000\nnord\tbackground=#2e3440 color1=#bf616a\n"
	if err := os.WriteFile(filepath.Join(c.share(), "theme-colors.tsv"), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := c.ThemeColors("nord"); got["background"] != "#2e3440" || got["color1"] != "#bf616a" {
		t.Fatalf("cores erradas: %v", got)
	}
}

// alguns temas do termux-styling usam "chave: valor" e comentários com "!"
func TestCoresComDoisPontos(t *testing.T) {
	c := &Config{Home: t.TempDir()}
	if err := os.MkdirAll(filepath.Join(c.Home, ".termux"), 0o755); err != nil {
		t.Fatal(err)
	}
	data := "! background: #111111\nbackground: #1d2021\ncolor1  : #cc241d\n"
	if err := os.WriteFile(filepath.Join(c.Home, ".termux", "colors.properties"), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := c.Colors(); len(got) != 2 || got["background"] != "#1d2021" || got["color1"] != "#cc241d" {
		t.Fatalf("cores erradas: %v", got)
	}
}
