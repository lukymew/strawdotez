package ui

import (
	"fmt"
	"strconv"
	"strings"
)

// Palette troca as cores das telas do straw. O terminal (Termux) não muda.
type Palette struct {
	ID, Name string
	colors   map[string]string // código ANSI padrão -> código do tema
	base     string            // fundo e texto da tela inteira ("" = os do terminal)
	screen   string            // cor do fundo para o terminal todo ("#rrggbb"; "" = a dele)
	bar      string            // fundo da barra de baixo ("" = cinza bem escuro)
}

// scheme são as cores de um tema, em "#rrggbb".
type scheme struct {
	id, name            string
	bg, fg, dim, line   string // fundo, texto, texto fraco e bordas
	accent, group       string // destaque e grupos (o roxo do protótipo)
	ok, warn, err       string
	selected, statusBar string // fundos da linha escolhida e da barra de baixo
	tab, selectedText   string // borda da aba atual e texto escolhido ("" = destaque)
}

// Os temas seguem as cores dos temas do Termux que o straw config oferece
// (termux-styling v0.32.1 e o Argonaut do repositório); o primeiro é o do protótipo.
var schemes = []scheme{
	{"straw", "Protótipo", "#0e141b", "#d7e0ea", "#7b8a9a", "#2a3644", "#5cc8ff", "#9d7bff", "#5fd08a", "#e6c07b", "#ff6b6b", "#1b2a3a", "#141c25", "", ""},
	{"argonaut", "Argonaut", "#0e1019", "#fffaf4", "#8a8f9e", "#ffb900", "#00d8eb", "#9a5feb", "#8ce10b", "#ffd242", "#ff2740", "#1e2436", "#171a26", "", ""},
	{"dracula", "Dracula", "#282a36", "#f8f8f2", "#6272a4", "#44475a", "#bd93f9", "#ff79c6", "#50fa7b", "#f1fa8c", "#ff5555", "#44475a", "#191a21", "#ff79c6", "#f8f8f2"},
	{"gruvbox", "Gruvbox Dark", "#1d2021", "#ebdbb2", "#a89984", "#fe8019", "#83a598", "#d3869b", "#b8bb26", "#fabd2f", "#fb4934", "#3c3836", "#282828", "", ""},
	{"gruvbox-light", "Gruvbox Light", "#f9f5d7", "#3c3836", "#7c6f64", "#af3a03", "#076678", "#8f3f71", "#5f5a0c", "#8f5a10", "#9d0006", "#ebdbb2", "#f2e5bc", "", ""},
	{"nord", "Nord", "#2e3440", "#d8dee9", "#9aa5bd", "#4c566a", "#88c0d0", "#b48ead", "#a3be8c", "#ebcb8b", "#d57780", "#434c5e", "#3b4252", "", ""},
	{"solarized", "Solarized Dark", "#002b36", "#93a1a1", "#6c838c", "#2aa198", "#3a9be0", "#8489d6", "#98ad00", "#c99a06", "#ec5f5c", "#073642", "#073642", "", ""},
	{"solarized-light", "Solarized Light", "#fdf6e3", "#586e75", "#7b8d8f", "#1d7a73", "#1a6fae", "#5358a8", "#5f6e00", "#8a6800", "#c02b28", "#eee8d5", "#eee8d5", "", ""},
	{"tomorrow", "Tomorrow Night", "#1d1f21", "#c5c8c6", "#969896", "#b294bb", "#81a2be", "#b294bb", "#b5bd68", "#f0c674", "#cc6666", "#373b41", "#282a2e", "", ""},
	{"material", "Material", "#263238", "#eceff1", "#90a4ae", "#80cbc4", "#81d4fa", "#f48fb1", "#9ccc65", "#ffc107", "#ff9800", "#37474f", "#1e272c", "", ""},
	{"zenburn", "Zenburn", "#000010", "#ffffff", "#8a8a8a", "#f0dfaf", "#71bebe", "#cf9ebe", "#aece92", "#fff796", "#cf6171", "#1c1c34", "#0c0c22", "", ""},
	{"ubuntu", "Ubuntu", "#300a24", "#ffffff", "#b8a6b3", "#f07746", "#34e2e2", "#c59ac0", "#8ae234", "#fce94f", "#ff6b5e", "#5e2750", "#2c001e", "", ""},
	{"matrix", "Matrix", "#050b05", "#9cffac", "#3f9a52", "#12461f", "#00ff41", "#00c83c", "#00ff41", "#c8ff5a", "#ff5c5c", "#0d2b12", "#0a170c", "", ""},
}

// triple converte "#rrggbb" em "r;g;b".
func triple(hex string) string {
	n, _ := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
	return fmt.Sprintf("%d;%d;%d", n>>16&255, n>>8&255, n&255)
}

func rgb(hex string) string { return "38;2;" + triple(hex) }

func (s scheme) palette() Palette {
	if s.tab == "" {
		s.tab = s.accent
	}
	if s.selectedText == "" {
		s.selectedText = s.accent
	}
	return Palette{ID: s.id, Name: s.name,
		bar: "48;2;" + triple(s.statusBar), screen: s.bg,
		base: rgb(s.fg) + ";48;2;" + triple(s.bg),
		colors: map[string]string{
			"36": rgb(s.accent), "1;36": "1;" + rgb(s.accent), "1;33": "1;" + rgb(s.accent),
			"37": rgb(s.fg), "1;37": "1;" + rgb(s.fg), "2": rgb(s.dim), "90": rgb(s.line),
			"35": rgb(s.group), "1;35": "1;" + rgb(s.group), "95": rgb(s.group),
			"32": rgb(s.ok), "92": rgb(s.ok), "33": rgb(s.warn), "31": rgb(s.err),
			"7":  "1;" + rgb(s.selectedText) + ";48;2;" + triple(s.selected),
			"94": rgb(s.tab),
		}}
}

// Palettes são os temas do menu; o primeiro é o padrão. "Terminal" usa as cores dele.
var Palettes = func() []Palette {
	out := []Palette{schemes[0].palette(), {ID: "default", Name: "Terminal", colors: map[string]string{"94": "36"}}}
	for _, s := range schemes[1:] {
		out = append(out, s.palette())
	}
	return out
}()

// PaletteByID devolve o tema (o padrão, se não existir).
func PaletteByID(id string) Palette {
	for _, p := range Palettes {
		if p.ID == id {
			return p
		}
	}
	return Palettes[0]
}

// next devolve o tema seguinte na lista.
func (p Palette) prev() Palette {
	for i, q := range Palettes {
		if q.ID == p.ID {
			return Palettes[(i+len(Palettes)-1)%len(Palettes)]
		}
	}
	return Palettes[len(Palettes)-1]
}

func (p Palette) next() Palette {
	for i, q := range Palettes {
		if q.ID == p.ID {
			return Palettes[(i+1)%len(Palettes)]
		}
	}
	return Palettes[min(1, len(Palettes)-1)]
}
