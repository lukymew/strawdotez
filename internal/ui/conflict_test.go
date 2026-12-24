package ui

import (
	"testing"

	"github.com/lukymew/strawdotez/internal/app"
)

// conflictRepo: os dois arquivos foram mudados no aparelho.
type conflictRepo struct{ fakeRepo }

func (conflictRepo) Status() ([]app.File, error) {
	return []app.File{{Path: ".bashrc", Note: "MM", Conflict: true}, {Path: ".zshrc", Note: "MM", Conflict: true}}, nil
}

func TestPerguntaDentroDoMenu(t *testing.T) {
	for _, c := range []struct {
		taps []string
		want []string
	}{
		{[]string{"Sobrescrever", "Pular"}, []string{".bashrc"}},
		{[]string{"Pular", "Sobrescrever"}, []string{".zshrc"}},
		{[]string{"Todos"}, []string{".bashrc", ".zshrc"}},
		{[]string{"Pular", "Pular"}, nil},
		{[]string{"Cancelar"}, nil},
	} {
		for _, size := range [][2]int{{46, 40}, {120, 34}} {
			var got []string
			a := newApp(size[0], size[1])
			a.Repo = conflictRepo{}
			a.Quiet = func(ch app.Choice) error { got = ch.Files; return nil }
			for k, v := range map[string]string{"over": "Sobrescrever", "skip": "Pular", "over_all": "Todos",
				"cancel": "Cancelar", "menu_apply": "Aplicar", "confirm_btn": "Confirmar?"} {
				a.D.Msg[k] = v
			}
			a.activate("status")
			a.files.marked[".bashrc"], a.files.marked[".zshrc"] = true, true
			tapOn(t, a, "Aplicar")
			tapOn(t, a, "Confirmar?")
			for _, s := range c.taps {
				a.View()
				if tapOn(t, a, s) != ActNone {
					t.Fatal(size, c.taps, "não deveria ir ao terminal")
				}
			}
			if len(got) != len(c.want) || len(got) > 0 && got[0] != c.want[0] {
				t.Fatal(size, c.taps, "aplicou", got)
			}
			if len(a.files.ask) != 0 || a.files.open != "" {
				t.Fatal(size, c.taps, "deveria voltar para a lista")
			}
		}
	}
}

// O Aplicar do Início também pergunta dentro do menu.
func TestAplicarDoInicioPergunta(t *testing.T) {
	a := newApp(46, 40)
	a.Repo = conflictRepo{}
	var got []string
	a.Quiet = func(ch app.Choice) error { got = ch.Files; return nil }
	a.D.Msg["menu_apply"], a.D.Msg["confirm_btn"], a.D.Msg["over_all"] = "Aplicar", "Confirmar?", "Todos"
	tapOn(t, a, "Aplicar")
	if tapOn(t, a, "Confirmar?") != ActNone || a.ID() != "status" || len(a.files.ask) != 2 {
		t.Fatal("deveria abrir a pergunta no Status")
	}
	if tapOn(t, a, "Todos") != ActNone || len(got) != 2 {
		t.Fatal("aplicou", got)
	}
}

// Com pacote marcado, Prévia fica na tela sem precisar descer.
func TestPreviaFixaNaLoja(t *testing.T) {
	a := newApp(46, 30)
	a.activate("store")
	a.Tools.Marked["jq"] = true
	a.D.Msg["preview"] = "Previa %d"
	tapOn(t, a, "Previa 1")
	if !a.shop.preview {
		t.Fatal("deveria abrir a confirmação")
	}
}
