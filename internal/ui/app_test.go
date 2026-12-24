package ui

import (
	"strings"
	"testing"

	"github.com/lukymew/strawdotez/internal/data"
)

func appData() *data.Data {
	return &data.Data{Msg: map[string]string{
		"tab_status": "Status", "tab_managed": "Ger.", "tab_sync": "Sync", "pkg_count": "%d pacotes %d marcados %s", "preview": "Prévia %d", "seg_packages": "Pacotes", "seg_projects": "Projetos", "tab_home": "Início", "tab_tools": "Ferr.", "tab_store": "Loja", "tab_profiles": "Perfis",
		"tab_scripts": "Scripts", "tab_config": "Config", "tab_more": "Mais", "tab_backup": "Backup", "btn_tools": "Pacotes", "more_doctor": "Diagnóstico", "home_tagline": "tudo em um comando", "home_system": "Sistema", "home_profile": "perfil", "home_device": "aparelho", "btn_about": "Ajuda",
		"sub_update": "baixa e aplica", "sub_diff": "chezmoi diff", "sub_apply": "com cópia antes", "sub_undo": "última cópia", "bkp_create": "Criar backup", "bkp_none": "Nenhum backup",
		"menu_tools": "Ferramentas", "menu_diff": "Ver o que muda", "menu_update": "Atualizar", "menu_apply": "Aplicar", "menu_undo": "Desfazer", "confirm_btn": "Confirmar?",
		"ask_update": "de novo", "ask_apply": "de novo", "ask_undo": "volta %s", "undo_none": "sem copia",
		"menu_about": "Versão",
		"quit":       "Sair", "open_btn": "Abrir", "home_env": "Ambiente: %s",
		"ui_title": "tools", "ui_back": "Voltar", "quit_btn": "Fechar", "ui_install": "Instalar %d", "group_cli": "CLI", "group_net": "Rede",
	}}
}

func newApp(w, h int) *App {
	a := &App{D: appData(), Th: Theme{Plain: true}, Info: AppInfo{Env: "Termux"}, W: w, H: h}
	a.NewTools = func() *Model {
		m := sample()
		m.W, m.H = a.W, a.bodyHeight()
		return m
	}
	return a
}

// tapOn toca no texto s, onde ele estiver na tela.
func tapOn(t *testing.T, a *App, s string) Action {
	t.Helper()
	for y, l := range strings.Split(a.View(), "\n") {
		if i := strings.Index(l, s); i >= 0 {
			return a.Update(Key{Kind: KClick, X: cells(l[:i]), Y: y})
		}
	}
	t.Fatalf("%q não está na tela:\n%s", s, a.View())
	return ActNone
}

func TestAppAbas(t *testing.T) {
	for _, size := range [][2]int{{40, 24}, {40, 14}, {110, 30}} {
		a := newApp(size[0], size[1])
		tapOn(t, a, "Loja")
		if !a.inTools() {
			t.Fatal("deveria abrir os pacotes")
		}
		tapOn(t, a, "jq")
		if !a.Tools.Marked["jq"] {
			t.Fatalf("%v: toque dentro do menu deveria marcar", size)
		}
		tapOn(t, a, "Voltar")
		if a.ID() != "home" {
			t.Fatal("Voltar leva ao Início")
		}
		if tapOn(t, a, "Config") != ActOpen || a.Open != "config" {
			t.Fatal("Config abre fora do menu")
		}
		if tapOn(t, a, "Ver o que muda") != ActOpen || a.Open != "diff" {
			t.Fatal("botão do diff")
		}
		if tapOn(t, a, "Sair") != ActQuit {
			t.Fatal("Sair")
		}
	}
}

func TestAppTeclado(t *testing.T) {
	a := newApp(40, 24)
	for range 4 {
		a.Update(Key{Kind: KRight})
	}
	if !a.inTools() {
		t.Fatal("quatro setas à direita vão para a Loja")
	}
	a.Update(Key{Kind: KEsc})
	a.Update(Key{Kind: KLeft})
	if a.ID() != "more" || a.Update(Key{Kind: KEnter}) != ActOpen || a.Open != "doctor" {
		t.Fatal("seta esquerda dá a volta e Enter abre o 1º item")
	}
	a.Update(Key{Kind: KEsc})
	if a.ID() != "home" || a.Update(Key{Kind: KEsc}) != ActQuit {
		t.Fatal("Esc volta e depois sai")
	}
}

func TestAppLargura(t *testing.T) {
	for _, size := range [][2]int{{24, 14}, {40, 24}, {89, 20}, {110, 30}} {
		a := newApp(size[0], size[1])
		for i := range appTabs {
			a.show(i)
			lines := strings.Split(a.View(), "\n")
			if len(lines) > a.H {
				t.Errorf("%v %s: %d linhas", size, a.ID(), len(lines))
			}
			for _, l := range lines {
				if cells(l) > a.W {
					t.Errorf("%v %s: linha larga (%d): %q", size, a.ID(), cells(l), l)
				}
			}
		}
	}
}

func TestVoltarESairEmTodasAsAbas(t *testing.T) {
	for _, size := range [][2]int{{40, 24}, {44, 16}, {110, 8}} {
		for i := 1; i < len(appTabs); i++ {
			a := newApp(size[0], size[1])
			a.Catalog, a.Config, a.Backups = fakeCat{}, &fakeCfg{"pt"}, &fakeBkp{}
			a.show(i)
			if tapOn(t, a, "[ Fechar ]") != ActQuit {
				t.Fatalf("%v aba %s: Sair não fecha", size, appTabs[i].ID)
			}
			tapOn(t, a, "Voltar")
			if a.ID() != "home" {
				t.Fatalf("%v aba %s: Voltar não volta", size, appTabs[i].ID)
			}
		}
	}
}

// A barra de cima é a primeira linha: não há moldura em volta.
func TestSemMoldura(t *testing.T) {
	for _, size := range [][2]int{{44, 24}, {46, 40}, {80, 45}, {120, 30}} {
		for i := range appTabs {
			a := newApp(10, 10)
			a.Catalog, a.Config, a.Backups = fakeCat{}, &fakeCfg{"pt"}, &fakeBkp{}
			a.Resize(size[0], size[1])
			a.show(i)
			lines := strings.Split(a.View(), "\n")
			if len(lines) != size[1] || !strings.Contains(lines[0], "strawdotez") {
				t.Fatalf("%v %s: %d linhas, topo %q", size, a.ID(), len(lines), lines[0])
			}
			for _, l := range lines {
				if cells(l) > size[0] {
					t.Fatalf("%v %s: largura %d: %q", size, a.ID(), cells(l), l)
				}
			}
			if i > 0 {
				tapOn(t, a, "← Voltar")
				if a.ID() != "home" {
					t.Fatalf("%v: Voltar", size)
				}
			}
		}
	}
}

// A aba Scripts é a própria lista: Esc volta ao Início, e reler não a fecha.
func TestAbaScripts(t *testing.T) {
	a := newApp(46, 40)
	a.Catalog = fakeCat{}
	a.activate("scripts")
	if a.ID() != "scripts" || a.catID() != "scripts" {
		t.Fatal(a.ID(), a.catID())
	}
	a.reload()
	if a.catID() != "scripts" {
		t.Fatal("reler não pode fechar a lista")
	}
	a.Update(Key{Kind: KEsc})
	if a.ID() != "home" {
		t.Fatal("Esc volta ao Início:", a.ID())
	}
}
