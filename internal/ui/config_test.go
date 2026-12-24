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

func cfgApp(h int) *App {
	a := newApp(60, h)
	a.Config = &fakeCfg{"pt"}
	for k, v := range map[string]string{"cfg_b_lang": "Idioma", "cfg_emoji": "Emojis", "cfg_b_more": "Nome e e-mail",
		"cfg_apply_all": "Aplicar", "cfg_on": "ligado", "cfg_off": "desligado", "cfg_b_menu": "Menu",
		"cfg_group_look": "Aparência", "cfg_group_extras": "Extras"} {
		a.D.Msg[k] = v
	}
	return a
}

func TestAbaConfig(t *testing.T) {
	a := cfgApp(50)
	on, theme := false, ""
	a.SetEmoji = func(v bool) error { on = v; return nil }
	a.SetTheme = func(id string) error { theme = id; return nil }
	tapOn(t, a, "Config")
	tapOn(t, a, "Menu: Protótipo")
	if theme != "default" {
		t.Fatal("o toque deveria trocar o tema:", theme)
	}
	tapOn(t, a, "Emojis: desligado")
	if !on {
		t.Fatal("deveria ligar os emojis")
	}
	if tapOn(t, a, "Aplicar") != ActNone {
		t.Fatal("sem escolha não há o que aplicar")
	}
	tapOn(t, a, "Idioma: pt")
	tapOn(t, a, "Idioma: en •")
	if len(a.cfg.pending) != 0 {
		t.Fatal("voltar ao valor gravado desfaz a escolha")
	}
	tapOn(t, a, "Idioma: pt")
	if tapOn(t, a, "Aplicar (1)") != ActApply || a.Changes["lang"] != "en" {
		t.Fatal("aplicar:", a.Changes)
	}
	if tapOn(t, a, "Nome e e-mail") != ActOpen || a.Open != "config-bash" {
		t.Fatal("mais opções")
	}
}

func TestConfigGruposAbremEFecham(t *testing.T) {
	a := cfgApp(50)
	tapOn(t, a, "Config")
	tapOn(t, a, "Aparência")
	if strings.Contains(a.View(), "Idioma") {
		t.Fatalf("deveria fechar:\n%s", a.View())
	}
	tapOn(t, a, "Aparência")
	if !strings.Contains(a.View(), "Idioma") {
		t.Fatal("deveria abrir de novo")
	}
}

// Deslizar o dedo move o destaque; o botão Enter fixo escolhe.
func TestConfigDedoEEnter(t *testing.T) {
	for _, h := range []int{16, 24, 50} {
		a := cfgApp(h)
		tapOn(t, a, "Config")
		a.Update(Key{Kind: KWheelDown}) // do título do grupo para o idioma
		tapOn(t, a, "⏎ Enter")
		if a.cfg.pending["lang"] != "en" {
			t.Fatalf("h=%d: deveria escolher en:\n%s", h, a.View())
		}
		for _, l := range strings.Split(a.View(), "\n") {
			if n := cells(l); n > 60 {
				t.Fatalf("linha com %d colunas: %q", n, l)
			}
		}
		if n := len(strings.Split(a.View(), "\n")); n > h {
			t.Fatalf("h=%d: %d linhas", h, n)
		}
	}
}

// A prévia usa as cores do Termux e cabe na tela; o logo próprio abre no editor.
func TestConfigPreviaELogo(t *testing.T) {
	a := cfgApp(60)
	a.Th.Color = true
	a.Config = &logoCfg{fakeCfg{"pt"}}
	a.D.Msg["cfg_preview"], a.D.Msg["cfg_b_logoedit"] = "prévia", "Editar logo"
	a.D.Msg["cfg_b_logo"], a.D.Msg["cfg_b_logonew"] = "Logo", "Novo logo"
	a.TermColors = func() map[string]string {
		return map[string]string{"background": "#000000", "foreground": "#ffffff", "color1": "#ff0000"}
	}
	a.show(tabIndex("config"))
	view := plain(a.View())
	if !strings.Contains(view, "PRÉVIA") || !strings.Contains(view, "echo \"olá\"") {
		t.Fatalf("sem a prévia:\n%s", view)
	}
	for _, l := range strings.Split(view, "\n") {
		if cells(l) > 60 {
			t.Fatalf("linha larga demais: %q", l)
		}
	}
	a.Th.Color = false
	tapOn(t, a, "Logo:")
	tapOn(t, a, "○ meu-1")
	if a.cfg.pending["logo"] != "meu-1" {
		t.Fatal("escolher o logo", a.cfg.pending)
	}
	if tapOn(t, a, "Editar logo") != ActOpen || a.Open != "logo-edit:meu-1" {
		t.Fatal("editar o logo")
	}
}

type logoCfg struct{ fakeCfg }

func (l *logoCfg) Options(key string) []app.Option {
	if key == "logo" {
		return []app.Option{{Value: "obscure", Name: "obscure"}, {Value: "meu-1", Name: "meu-1"}}
	}
	return l.fakeCfg.Options(key)
}
func (l *logoCfg) LogoText(name string) string { return "desenho de " + name }
func (l *logoCfg) OwnLogo(name string) bool    { return name == "meu-1" }

func (l *logoCfg) Keys() []string { return []string{"lang", "logo"} }

func TestConfigEmTelaLarga(t *testing.T) {
	a := newApp(120, 40)
	a.Config = &fakeCfg{"pt"}
	a.activate("config")
	lines := strings.Split(a.View(), "\n")
	found := false
	for _, l := range lines {
		if i := strings.Index(l, "╭"); i >= 0 && cells(l[:i]) >= 30 {
			found = true
			if cells(strings.TrimRight(l, " ")) > 30+configWidth {
				t.Fatalf("caixa larga demais: %q", l)
			}
		}
	}
	if !found {
		t.Fatalf("as caixas deveriam ficar no meio:\n%s", a.View())
	}
	tapOn(t, a, "cfg_b_lang")
}
