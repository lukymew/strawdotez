package ui

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/lukymew/strawdotez/internal/app"
	"github.com/lukymew/strawdotez/internal/tools"
)

// Quanto custa montar a tela do menu (roda a cada toque).
func BenchmarkTela(b *testing.B) {
	a := newApp(110, 30)
	a.show(1)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a.View()
	}
}

// benchApp usa a Config de verdade (arquivos numa pasta temporária) e um catálogo do
// tamanho do real, para medir o que o celular faz a cada toque.
func benchApp(b *testing.B) *App {
	home := b.TempDir()
	write := func(name, text string) {
		p := filepath.Join(home, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			b.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			b.Fatal(err)
		}
	}
	write(".config/chezmoi/chezmoi.toml", "[data]\n    lang = \"pt\"\n    shell = \"bash\"\n    theme = \"default\"\n")
	write(".local/share/strawdotez/themes.tsv", strings.Repeat("tema\tUm tema\n", 12))
	write(".local/share/strawdotez/fonts.tsv", strings.Repeat("fonte\tUma fonte\n", 8))
	write(".local/share/strawdotez/logos/obscure.txt", "logo\n")
	write(".termux/colors.properties", "background=#000000\nforeground=#ffffff\ncolor1=#ff0000\n")
	cfg := &app.Config{Home: home, Env: "termux"}
	var all []tools.Entry
	for i := range 60 {
		all = append(all, tools.Entry{Pkg: "pacote" + strconv.Itoa(i), Module: "modulo", Group: []string{"cli", "dev", "net"}[i/20], Tool: "Descrição do pacote"})
	}
	a := newApp(48, 40)
	a.Th.Color = true
	a.Config, a.TermColors = cfg, cfg.Colors
	a.NewTools = func() *Model { return New(all, map[string]bool{}, 48, 40) }
	return a
}

func benchTab(b *testing.B, id string) {
	a := benchApp(b)
	a.activate(id)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a.Update(Key{Kind: []KeyKind{KDown, KUp}[i%2]})
		a.View()
	}
}

// Um deslizar do dedo: tecla e redesenho.
func BenchmarkConfig(b *testing.B) { benchTab(b, "config") }
func BenchmarkLoja(b *testing.B)   { benchTab(b, "store") }
func BenchmarkInicio(b *testing.B) {
	a := benchApp(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a.Update(Key{Kind: []KeyKind{KDown, KUp}[i%2]})
		a.View()
	}
}

// shown tem de dar o mesmo que tirar as cores e medir.
func TestLarguraSemCores(t *testing.T) {
	for _, s := range []string{"", "abc", "\x1b[1;36mação\x1b[0m │", "\x1b[38;2;1;2;3m🧰 ok\x1b[0m✔ ← ⚙️", "solto \x1b["} {
		if got, want := shown(s), cells(plain(s)); got != want {
			t.Errorf("%q: %d, esperava %d", s, got, want)
		}
	}
}
