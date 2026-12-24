package ui

import (
	"strings"
	"testing"

	"github.com/lukymew/strawdotez/internal/app"
)

type fakeRepo struct{}

func (fakeRepo) list() ([]app.File, error) {
	return []app.File{{Path: ".bashrc", Note: "M"}, {Path: ".config/nvim/init.lua", Note: "A"}}, nil
}
func (f fakeRepo) Status() ([]app.File, error)        { return f.list() }
func (f fakeRepo) Managed() ([]app.File, error)       { return f.list() }
func (f fakeRepo) Source() ([]app.File, error)        { return f.list() }
func (fakeRepo) Diff(string) (string, error)          { return "+novo\x1b]52;roubo\x07\n-velho", nil }
func (fakeRepo) Content(string) (string, error)       { return "conteudo", nil }
func (fakeRepo) SourceContent(string) (string, error) { return "fonte", nil }

func TestAbasDeArquivos(t *testing.T) {
	a := newApp(46, 40)
	a.Repo = fakeRepo{}
	a.activate("status")
	tapOn(t, a, "~/.bashrc")
	if a.files.text[0] != "+novo]52;roubo" {
		t.Fatalf("controles do terminal não podem passar: %q", a.files.text[0])
	}
	a.Update(Key{Kind: KEsc})
	if a.files.open != "" || a.ID() != "status" {
		t.Fatal("Esc fecha o detalhe")
	}
	a.activate("managed")
	tapOn(t, a, "~/.config/nvim")
	tapOn(t, a, "init.lua")
	if a.files.text[0] != "conteudo" {
		t.Fatal("conteúdo")
	}
	tapOn(t, a, "Voltar")
	tapOn(t, a, "Voltar")
	if a.ID() != "managed" || a.files.folder != "" {
		t.Fatal("Voltar sobe um passo de cada vez")
	}
	a.activate("status")
	a.View()
	for _, z := range a.zones {
		if z.id == "mark:.bashrc" {
			a.tap(z.id)
			break
		}
	}
	a.D.Msg["menu_apply"], a.D.Msg["confirm_btn"] = "Aplicar", "Confirmar?"
	if tapOn(t, a, "Aplicar") != ActNone {
		t.Fatal("aplicar pede o 2º toque")
	}
	if tapOn(t, a, "Confirmar?") != ActRun || len(a.Run.Files) != 1 || a.Run.Files[0] != ".bashrc" {
		t.Fatalf("aplica só os marcados: %+v", a.Run)
	}
}

func TestProjetos(t *testing.T) {
	a := newApp(46, 40)
	a.activate("store")
	tapOn(t, a, "Projetos")
	tapOn(t, a, "chezmoi-tui")
	a.D.Msg["confirm_yes"] = "Confirmar"
	if tapOn(t, a, "Confirmar") != ActRun || a.Run.Clone != "https://github.com/tetsuya-dev-jp/chezmoi-tui" {
		t.Fatalf("%+v", a.Run)
	}
	for _, r := range "https://github.com/a/q" {
		if a.Update(Key{Kind: KRune, R: r}) != ActNone {
			t.Fatal("digitar não pode sair do menu")
		}
	}
	a.shop.cursor = 99
	a.Update(Key{Kind: KEnter})
	if a.shop.clone != "https://github.com/a/q" {
		t.Fatal(a.shop.clone)
	}
}

func TestPreviaDePacotes(t *testing.T) {
	a := newApp(46, 40)
	a.activate("store")
	a.Update(Key{Kind: KSpace})
	if a.Update(Key{Kind: KEnter}) != ActNone || !a.shop.preview {
		t.Fatal("Enter mostra a prévia antes de instalar")
	}
	if a.Update(Key{Kind: KEnter}) != ActInstall {
		t.Fatal("2º Enter instala")
	}
}

// Na lista de arquivos o dedo leva o destaque, e sem emojis ligados nenhum aparece.
func TestArquivosDedoEPastas(t *testing.T) {
	a := newApp(46, 40)
	a.Repo = fakeRepo{}
	a.activate("managed")
	if strings.Contains(a.View(), "📁") {
		t.Fatalf("emoji com os emojis desligados:\n%s", a.View())
	}
	a.Update(Key{Kind: KWheelDown})
	if a.files.cursor != 1 {
		t.Fatal("o dedo deveria levar o destaque:", a.files.cursor)
	}
}

func TestFerramentasDedo(t *testing.T) {
	a := newApp(46, 30)
	a.activate("tools")
	a.Update(Key{Kind: KWheelDown})
	a.View()
	a.Update(Key{Kind: KWheelDown})
	if a.cursorAt != 2 {
		t.Fatal("o dedo deveria levar o destaque:", a.cursorAt)
	}
}

func (f fakeRepo) Unmanaged() ([]app.File, error) { return []app.File{{Path: ".tmux.conf"}}, nil }
func (fakeRepo) Current(string) (string, error)   { return "set -g mouse on", nil }
func (fakeRepo) CanReAdd(string) bool             { return true }
func (fakeRepo) ReAdd(p string) error             { kept = append(kept, "readd "+p); return nil }
func (fakeRepo) Add(p string) error               { kept = append(kept, "add "+p); return nil }

var kept []string

// Guardar e adicionar pedem o 2º toque, e Cancelar não faz nada.
func TestGuardarEAdicionar(t *testing.T) {
	kept = nil
	a := newApp(46, 40)
	a.Repo = fakeRepo{}
	a.D.Msg["readd_do"], a.D.Msg["add_do"], a.D.Msg["add_file"] = "Guardar", "Adicionar", "Novo arquivo"
	a.D.Msg["confirm_btn"], a.D.Msg["cancel"] = "Confirmar?", "Cancelar"
	a.activate("status")
	tapOn(t, a, "~/.bashrc")
	tapOn(t, a, "Guardar")
	tapOn(t, a, "Cancelar")
	tapOn(t, a, "Guardar")
	if len(kept) != 0 {
		t.Fatal("não podia agir sem confirmar:", kept)
	}
	tapOn(t, a, "Confirmar?")
	a.activate("managed")
	tapOn(t, a, "Novo arquivo")
	tapOn(t, a, "~/.tmux.conf")
	tapOn(t, a, "Adicionar")
	tapOn(t, a, "Confirmar?")
	if strings.Join(kept, ",") != "readd .bashrc,add .tmux.conf" {
		t.Fatal(kept)
	}
}

// No Status, espaço marca e desmarca; Enter continua abrindo.
func TestStatusMarcaComEspaco(t *testing.T) {
	for _, size := range [][2]int{{46, 40}, {120, 34}} {
		a := newApp(size[0], size[1])
		a.Repo = fakeRepo{}
		a.activate("status")
		a.Update(Key{Kind: KSpace})
		if !a.files.marked[".bashrc"] || a.files.open != "" {
			t.Fatal(size, "espaço deveria só marcar")
		}
		a.Update(Key{Kind: KSpace})
		if len(a.marked()) != 0 {
			t.Fatal(size, "o 2º espaço desmarca")
		}
	}
}

func TestArquivosEmDuasColunas(t *testing.T) {
	a := newApp(120, 34)
	a.Repo = fakeRepo{}
	a.activate("source")
	rows := a.fileRows()
	a.filesTap(rows[0].id)
	v := a.View()
	for _, r := range rows {
		if !strings.Contains(v, r.title[len("▦ "):]) {
			t.Fatalf("a lista continua ao lado do arquivo:\n%s", v)
		}
	}
	for _, l := range strings.Split(v, "\n") {
		if shown(l) > 120 {
			t.Fatalf("linha passa da tela: %q", l)
		}
	}
}

func TestPreviaSegueODestaque(t *testing.T) {
	a := newApp(120, 34)
	a.Repo = fakeRepo{}
	a.activate("source")
	rows := a.fileRows()
	a.View()
	first := a.files.open
	a.Update(Key{Kind: KDown})
	a.View()
	if len(rows) > 1 && (first == "" || a.files.open == first) {
		t.Fatalf("a prévia acompanha o destaque: %q %q", first, a.files.open)
	}
	if !strings.Contains(a.View(), "╭─ "+a.files.open) {
		t.Fatal("o arquivo vem numa caixa")
	}
}
