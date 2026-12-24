package ui

import (
	"strings"
	"testing"
)

type gitFake struct {
	fakeRepo
	ran *[]string
}

func (g gitFake) Git(op string) (string, error) {
	*g.ran = append(*g.ran, op)
	if op == "changes" {
		return " M dot_bashrc.tmpl\n", nil
	}
	return "ok\n", nil
}

func TestSalvarPedeConfirmacao(t *testing.T) {
	var ran []string
	a := newApp(48, 40)
	a.Repo = gitFake{ran: &ran}
	a.activate("source")
	a.filesTap("git:commit")
	if !strings.Contains(a.View(), "dot_bashrc.tmpl") {
		t.Fatal("antes de salvar mostra o que vai")
	}
	a.filesTap("keep:")
	if len(ran) != 1 {
		t.Fatalf("o primeiro toque só pergunta: %v", ran)
	}
	a.filesTap("keep:")
	if len(ran) != 2 || ran[1] != "commit" {
		t.Fatalf("o segundo salva: %v", ran)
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

// Salvar e Enviar só aparecem para quem ligou nas opções avançadas.
func TestSalvarEEnviarEscondidos(t *testing.T) {
	a := newApp(46, 40)
	a.Repo = gitFake{ran: new([]string)}
	a.D.Msg["git_commit"], a.D.Msg["git_push"], a.D.Msg["git_pull"] = "Salvar", "Enviar", "Baixar"
	a.activate("source")
	v := a.View()
	if !strings.Contains(v, "Baixar") || strings.Contains(v, "Enviar") {
		t.Fatal("desligado: só Baixar e Histórico")
	}
	a.GitSend = true
	if v = a.View(); !strings.Contains(v, "Salvar") || !strings.Contains(v, "Enviar") {
		t.Fatal("ligado: mostra Salvar e Enviar")
	}
}
