package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/lukymew/strawdotez/internal/data"
)

func touchData() *data.Data {
	return &data.Data{Msg: map[string]string{
		"ui_title": "tools", "ui_back": "Voltar", "ui_install": "Instalar %d",
		"ui_confirm": "Confirmar %d", "ui_search_btn": "Buscar", "group_cli": "CLI", "group_net": "Rede",
	}}
}

// lineOf devolve a linha da tela que contém s.
func lineOf(t *testing.T, view, s string) int {
	t.Helper()
	for i, l := range strings.Split(view, "\n") {
		if strings.Contains(l, s) {
			return i
		}
	}
	t.Fatalf("%q não está na tela:\n%s", s, view)
	return -1
}

func TestParseMouse(t *testing.T) {
	ks := ParseKeys([]byte("\x1b[<0;5;4M\x1b[<0;5;4m\x1b[<64;1;1M\x1b[<65;1;1M"))
	if len(ks) != 3 || ks[0] != (Key{Kind: KClick, X: 4, Y: 3}) || ks[1].Kind != KWheelUp || ks[2].Kind != KWheelDown {
		t.Fatalf("veio %+v", ks)
	}
}

func TestSequenciaCortadaNaoViraEsc(t *testing.T) {
	full := "\x1b[<65;10;12M"
	for cut := 3; cut < len(full); cut++ {
		ready, rest := splitPartial([]byte(full[:cut]))
		if len(ready) != 0 {
			t.Fatalf("corte %d: sobrou %q", cut, ready)
		}
		ready, rest = splitPartial(append(rest, full[cut:]...))
		if ks := ParseKeys(ready); len(rest) != 0 || len(ks) != 1 || ks[0].Kind != KWheelDown {
			t.Fatalf("corte %d: %+v", cut, ks)
		}
	}
}

func TestToqueHome(t *testing.T) {
	for _, h := range []int{24, 12} {
		m := NewHome("Termux", 40, h)
		v := ViewHome(m, homeData(), Theme{Plain: true})
		if a := m.Update(Key{Kind: KClick, Y: lineOf(t, v, "Scripts")}); a != ActOpen || m.Chosen() != "scripts" {
			t.Fatalf("altura %d: %v %s", h, a, m.Chosen())
		}
		if m.Update(Key{Kind: KClick, Y: lineOf(t, v, "Sair")}) != ActQuit {
			t.Fatal("tocar em Sair deve sair")
		}
		if m.Update(Key{Kind: KClick, Y: 0}) != ActNone {
			t.Fatal("o cabeçalho não faz nada")
		}
	}
}

func TestToqueMarcaEInstala(t *testing.T) {
	m, d := sample(), touchData()
	view := func() string { return View(m, d, Theme{Plain: true}) }
	tap := func(s string) Action {
		v := view()
		y := lineOf(t, v, s)
		x := len([]rune(strings.Split(v, "\n")[y][:strings.Index(strings.Split(v, "\n")[y], s)]))
		return m.Update(Key{Kind: KClick, X: x, Y: y})
	}
	tap("nmap")
	if !m.Marked["nmap"] {
		t.Fatal("toque deveria marcar")
	}
	tap("nmap")
	if m.Marked["nmap"] {
		t.Fatal("segundo toque deveria desmarcar")
	}
	tap("tree")
	if len(m.Marked) != 0 {
		t.Fatal("instalado não marca")
	}
	tap("jq")
	if a := tap("Instalar 1"); a != ActNone {
		t.Fatalf("1º toque só pede confirmação: %v", a)
	}
	if a := tap("Confirmar 1"); a != ActInstall || m.MarkedList()[0] != "jq" {
		t.Fatalf("2º toque instala: %v %v", a, m.MarkedList())
	}
	view()
	if tap("Voltar") != ActQuit {
		t.Fatal("Voltar deve sair")
	}
}

func TestToqueNaBuscaLiberaTeclado(t *testing.T) {
	m := sample()
	m.Update(Key{Kind: KClick, Y: 2})
	if !m.Keyboard {
		t.Fatal("deveria desligar o toque")
	}
	m.Update(Key{Kind: KRune, R: 'j'})
	if m.Keyboard || string(m.Query) != "j" {
		t.Fatal("a primeira tecla religa o toque")
	}
}

func TestRolagem(t *testing.T) {
	m := sample()
	m.H = 8
	m.Update(Key{Kind: KWheelDown})
	if m.Offset != 1 || m.Cursor < m.Offset {
		t.Fatalf("offset %d cursor %d", m.Offset, m.Cursor)
	}
	for i := 0; i < 20; i++ {
		m.Update(Key{Kind: KWheelDown})
	}
	m.Update(Key{Kind: KWheelUp})
	for i := 0; i < 20; i++ {
		m.Update(Key{Kind: KWheelUp})
	}
	if m.Offset != 0 {
		t.Fatalf("não voltou ao topo: %d", m.Offset)
	}
}

func TestPausaDoTecladoVolta(t *testing.T) {
	m := sample()
	now := time.Unix(100, 0)
	on := keyboardPause(m, func() time.Time { return now })
	m.Update(Key{Kind: KClick, Y: 2})
	if on() {
		t.Fatal("toque na busca deveria pausar")
	}
	now = now.Add(2 * time.Second)
	if !on() || m.Keyboard {
		t.Fatal("deveria religar sozinho")
	}
}
