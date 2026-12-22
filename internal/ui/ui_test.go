package ui

import (
	"strings"
	"testing"

	"github.com/lukymew/strawdotez/internal/data"
	"github.com/lukymew/strawdotez/internal/tools"
)

func TestParseKeys(t *testing.T) {
	cases := []struct {
		in   string
		want []KeyKind
	}{
		{"\x1b", []KeyKind{KEsc}},
		{"\x1b[A", []KeyKind{KUp}},
		{"\x1b[B", []KeyKind{KDown}},
		{"\x1bOA", []KeyKind{KUp}},
		{"\x1b[5~", []KeyKind{KPgUp}},
		{"\x1b[6~", []KeyKind{KPgDn}},
		{"\x1b[C", []KeyKind{KRight}},
		{"\x1b[D", []KeyKind{KLeft}},
		{"\x1b[3~", nil}, // Delete é ignorado
		{"\r", []KeyKind{KEnter}},
		{" ", []KeyKind{KSpace}},
		{"\x7f", []KeyKind{KBackspace}},
		{"\x03", []KeyKind{KCtrlC}},
		{"ab", []KeyKind{KRune, KRune}},
		{"é", []KeyKind{KRune}},
		{"\x1b[A\x1b[B", []KeyKind{KUp, KDown}},
	}
	for _, c := range cases {
		var got []KeyKind
		for _, k := range ParseKeys([]byte(c.in)) {
			got = append(got, k.Kind)
		}
		if len(got) != len(c.want) {
			t.Errorf("%q: veio %v, esperava %v", c.in, got, c.want)
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("%q: veio %v, esperava %v", c.in, got, c.want)
			}
		}
	}
}

func sample() *Model {
	all := []tools.Entry{
		{Pkg: "jq", Module: "utils", Icon: "🧰", Group: "cli"},
		{Pkg: "tree", Module: "utils", Icon: "🧰", Group: "cli"},
		{Pkg: "nmap", Module: "network", Icon: "📡", Group: "net"},
	}
	return New(all, map[string]bool{"tree": true}, 40, 12)
}

func typ(m *Model, s string) {
	for _, k := range ParseKeys([]byte(s)) {
		m.Update(k)
	}
}

func TestSearchFiltersAndResetsCursor(t *testing.T) {
	m := sample()
	typ(m, "\x1b[B")
	typ(m, "nm")
	if v := m.Visible(); len(v) != 1 || v[0].Pkg != "nmap" || m.Cursor != 0 {
		t.Errorf("visíveis %v cursor %d", v, m.Cursor)
	}
	typ(m, "\x7f\x7f")
	if len(m.Visible()) != 3 {
		t.Error("backspace deve restaurar a lista")
	}
}

func TestMarkAndInstall(t *testing.T) {
	m := sample()
	typ(m, " ") // marca jq e desce
	typ(m, " ") // tree já está instalada: não marca
	if !m.Marked["jq"] || m.Marked["tree"] {
		t.Errorf("marcados: %v", m.Marked)
	}
	if act := m.Update(Key{Kind: KEnter}); act != ActInstall {
		t.Errorf("enter com marcados deve instalar, veio %v", act)
	}
	if got := m.MarkedList(); len(got) != 1 || got[0] != "jq" {
		t.Errorf("lista: %v", got)
	}
}

func TestEnterWithoutMarkInstallsCurrent(t *testing.T) {
	m := sample()
	if act := m.Update(Key{Kind: KEnter}); act != ActInstall || !m.Marked["jq"] {
		t.Errorf("enter sem marcas deve instalar o item atual (%v %v)", act, m.Marked)
	}
	m = sample()
	typ(m, "\x1b[B") // cursor em tree, já instalada
	if act := m.Update(Key{Kind: KEnter}); act != ActNone {
		t.Error("não deve reinstalar pacote instalado")
	}
}

func TestEscClearsThenQuits(t *testing.T) {
	m := sample()
	typ(m, "jq")
	if m.Update(Key{Kind: KEsc}) != ActNone || len(m.Query) != 0 {
		t.Error("primeiro Esc limpa a busca")
	}
	if m.Update(Key{Kind: KEsc}) != ActQuit {
		t.Error("segundo Esc sai")
	}
}

func TestCursorStaysInRange(t *testing.T) {
	m := sample()
	for i := 0; i < 10; i++ {
		typ(m, "\x1b[B")
	}
	if m.Cursor != 2 {
		t.Errorf("cursor %d, esperava 2", m.Cursor)
	}
	for i := 0; i < 10; i++ {
		typ(m, "\x1b[A")
	}
	if m.Cursor != 0 {
		t.Errorf("cursor %d, esperava 0", m.Cursor)
	}
}

func TestScrollKeepsCursorVisible(t *testing.T) {
	var all []tools.Entry
	for i := 0; i < 30; i++ {
		all = append(all, tools.Entry{Pkg: string(rune('a'+i%26)) + string(rune('a'+i/26)), Group: "cli"})
	}
	m := New(all, nil, 40, 10)
	for i := 0; i < 20; i++ {
		typ(m, "\x1b[B")
	}
	if m.Cursor < m.Offset || m.Cursor >= m.Offset+m.Rows() {
		t.Errorf("cursor %d fora da janela [%d,%d)", m.Cursor, m.Offset, m.Offset+m.Rows())
	}
}

func dat() *data.Data {
	return &data.Data{Msg: map[string]string{"ui_title": "tools", "ui_hint": "hint", "ui_hint_short": "short",
		"ui_selected": "%d marked", "ui_back": "Back", "ui_install": "Install %d", "group_cli": "🧰 CLI", "group_net": "Net", "tools_none": "none"}}
}

func TestViewContent(t *testing.T) {
	m := sample()
	typ(m, " ")
	out := View(m, dat(), Theme{})
	for _, w := range []string{"tools", "3/3", "CLI", "Net", "● jq", "✔ tree", "🧰 CLI", "1 marked"} {
		if !strings.Contains(out, w) {
			t.Errorf("falta %q:\n%s", w, out)
		}
	}
	if strings.Contains(out, "\x1b[") {
		t.Error("sem cor não deve ter escapes")
	}
	if !strings.Contains(View(m, dat(), Theme{Color: true}), "\x1b[") {
		t.Error("com cor deve ter escapes")
	}
	plain := View(m, dat(), Theme{Plain: true})
	if strings.Contains(plain, "🧰") || !strings.Contains(plain, "CLI") {
		t.Errorf("plain deve ter o texto sem emoji:\n%s", plain)
	}
}

func TestViewWidthNeverExceeded(t *testing.T) {
	m := sample()
	m.W = 24
	m.All[0].Module = strings.Repeat("longo", 20)
	for _, ln := range strings.Split(View(m, dat(), Theme{}), "\n") {
		if cells(ln) > m.W {
			t.Errorf("linha larga demais (%d): %q", cells(ln), ln)
		}
	}
}

func TestViewEmpty(t *testing.T) {
	m := sample()
	typ(m, "z;z") // ";" não vale em nome de pacote: só avisa que não achou
	if !strings.Contains(View(m, dat(), Theme{}), "none") {
		t.Error("lista vazia deve avisar")
	}
}

// ---- busca no repositório e instalação pelo nome

func typeText(m *Model, s string) {
	for _, r := range s {
		m.Update(Key{Kind: KRune, R: r})
	}
}

func repoModel(found []tools.Entry) (*Model, *int) {
	calls := 0
	m := New([]tools.Entry{{Pkg: "git", Module: "dev", Group: "dev"}}, map[string]bool{}, 60, 20)
	m.Search = func(q string) []tools.Entry { calls++; return found }
	return m, &calls
}

func TestEnterSemNadaNoCatalogoBuscaNoRepositorio(t *testing.T) {
	m, calls := repoModel([]tools.Entry{{Pkg: "htop-vim", Module: "repo", Group: "repo", Tool: "x"}})
	typeText(m, "htop")
	if m.NoMatch() == false || len(m.Visible()) != 0 {
		t.Fatal("deveria estar sem resultado antes da busca")
	}
	if a := m.Update(Key{Kind: KEnter}); a != ActNone || *calls != 1 {
		t.Fatalf("1º Enter deve só buscar: ação %v, buscas %d", a, *calls)
	}
	if v := m.Visible(); len(v) != 1 || v[0].Pkg != "htop-vim" {
		t.Fatalf("resultado do repositório: %+v", v)
	}
	// marcar e instalar o resultado
	m.Update(Key{Kind: KSpace})
	if a := m.Update(Key{Kind: KEnter}); a != ActInstall {
		t.Fatalf("esperava ActInstall, veio %v", a)
	}
	if got := m.MarkedList(); len(got) != 1 || got[0] != "htop-vim" {
		t.Errorf("marcados: %v", got)
	}
}

func TestRepositorioSemResultadoInstalaONomeDigitado(t *testing.T) {
	m, calls := repoModel(nil)
	typeText(m, "MeuPkg")
	m.Update(Key{Kind: KEnter}) // busca, nada
	if *calls != 1 || !m.NoMatch() {
		t.Fatalf("buscas %d, nomatch %v", *calls, m.NoMatch())
	}
	if a := m.Update(Key{Kind: KEnter}); a != ActInstall {
		t.Fatalf("2º Enter deve instalar o nome: %v", a)
	}
	if got := m.MarkedList(); len(got) != 1 || got[0] != "meupkg" {
		t.Errorf("deveria instalar meupkg (minúsculas): %v", got)
	}
	if *calls != 1 {
		t.Errorf("não deve buscar de novo: %d", *calls)
	}
}

func TestMudarAConsultaInvalidaAChecagem(t *testing.T) {
	m, calls := repoModel(nil)
	typeText(m, "foo")
	m.Update(Key{Kind: KEnter})
	m.Update(Key{Kind: KRune, R: 'x'}) // "foox": consulta nova, busca de novo
	if a := m.Update(Key{Kind: KEnter}); a != ActNone || *calls != 2 {
		t.Errorf("ação %v, buscas %d (esperava ActNone e 2)", a, *calls)
	}
}

func TestNomeInvalidoNaoBuscaNemInstala(t *testing.T) {
	m, calls := repoModel(nil)
	typeText(m, "a;b")
	for i := 0; i < 2; i++ {
		if a := m.Update(Key{Kind: KEnter}); a != ActNone {
			t.Fatalf("Enter %d: %v", i, a)
		}
	}
	if *calls != 0 || m.Custom != "" {
		t.Errorf("buscas %d, custom %q", *calls, m.Custom)
	}
}

func TestSemHookDeBuscaInstalaDireto(t *testing.T) {
	m := New(nil, map[string]bool{}, 60, 20)
	typeText(m, "abc")
	if a := m.Update(Key{Kind: KEnter}); a != ActInstall || m.MarkedList()[0] != "abc" {
		t.Errorf("ação %v, marcados %v", a, m.MarkedList())
	}
}

func TestViewMostraAvisosDeBuscaESemResultado(t *testing.T) {
	d := &data.Data{Msg: map[string]string{
		"ui_nomatch_search": "buscar no repo", "ui_nomatch_name": "instala %s direto", "group_repo": "Repo",
	}}
	m, _ := repoModel(nil)
	typeText(m, "abc")
	if v := View(m, d, Theme{Plain: true}); !strings.Contains(v, "buscar no repo") {
		t.Errorf("antes da busca:\n%s", v)
	}
	m.Update(Key{Kind: KEnter})
	if v := View(m, d, Theme{Plain: true}); !strings.Contains(v, "instala abc direto") {
		t.Errorf("depois da busca:\n%s", v)
	}
}
