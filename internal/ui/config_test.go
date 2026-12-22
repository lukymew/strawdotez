package ui

import (
	"strings"
	"testing"

	"github.com/lukymew/strawdotez/internal/app"
)

type fakeCfg struct{ lang string }

func (f *fakeCfg) Keys() []string    { return []string{"lang"} }
func (f *fakeCfg) Get(string) string { return f.lang }
func (f *fakeCfg) Options(string) []app.Option {
	return []app.Option{{Value: "pt", Name: "pt"}, {Value: "en", Name: "en"}}
}

func TestAbaConfig(t *testing.T) {
	for _, size := range [][2]int{{40, 24}, {110, 8}} {
		a := newApp(size[0], size[1])
		a.Config = &fakeCfg{"pt"}
		on := false
		a.SetEmoji = func(v bool) error { on = v; return nil }
		for k, v := range map[string]string{"cfg_lang": "Idioma", "cfg_emoji": "Emojis", "cfg_more": "Mais (nome)",
			"cfg_apply": "Aplicar: %s", "cfg_on": "ligado", "cfg_off": "desligado"} {
			a.D.Msg[k] = v
		}
		a.D.Msg["cfg_menu_theme"] = "Tema do menu"
		theme := ""
		a.SetTheme = func(id string) error { theme = id; return nil }
		tapOn(t, a, "Config")
		tapOn(t, a, "Tema do menu: Protótipo")
		if theme != "default" || a.Th.Palette.ID != "default" {
			t.Fatal("o toque deveria trocar o tema:", theme)
		}
		tapOn(t, a, "Emojis: desligado")
		if !on || a.Th.Plain {
			t.Fatal("deveria ligar os emojis")
		}
		tapOn(t, a, "Idioma: pt")
		if tapOn(t, a, "en") != ActNone {
			t.Fatal("um toque só não aplica")
		}
		if tapOn(t, a, "Aplicar: en") != ActApply || a.Key != "lang" || a.Value != "en" {
			t.Fatalf("%v: %s=%s", size, a.Key, a.Value)
		}
		a.show(a.Tab)
		if tapOn(t, a, "Mais (nome)") != ActOpen || a.Open != "config-bash" {
			t.Fatal("mais opções")
		}
	}
}

// Na Config não há caixas; o toque vale nas três linhas de cada opção.
func TestConfigSemCaixas(t *testing.T) {
	a := newApp(60, 40)
	a.Config = &fakeCfg{"pt"}
	tapOn(t, a, "Config")
	lines := strings.Split(a.View(), "\n")
	for y, l := range lines {
		if strings.Contains(l, "cfg_lang") {
			if strings.ContainsAny(lines[y-1]+l+lines[y+1], "╭╮╰╯│") {
				t.Fatalf("com caixa:\n%s", a.View())
			}
			a.Update(Key{Kind: KClick, X: 10, Y: y + 1})
			if a.cfg.key != "lang" {
				t.Fatal("a linha de baixo também deveria abrir a opção")
			}
			return
		}
	}
	t.Fatalf("sem a opção:\n%s", a.View())
}
