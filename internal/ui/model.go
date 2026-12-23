package ui

import (
	"slices"
	"strings"

	"github.com/lukymew/strawdotez/internal/pm"
	"github.com/lukymew/strawdotez/internal/tools"
)

// Action é o que o laço principal deve fazer depois de uma tecla.
type Action int

const (
	ActNone Action = iota
	ActQuit
	ActInstall
	ActExit // fechar o menu (botão Sair dentro das ferramentas)
)

// Model é o estado da tela (sem nada de terminal, para ser testável).
type Model struct {
	All       []tools.Entry
	Installed map[string]bool
	Query     []rune
	Area      string // grupo mostrado ("" = todos)
	Cursor    int
	Offset    int
	Marked    map[string]bool
	W, H      int

	// Busca no repositório e instalação pelo nome: quando a busca não acha nada no
	// catálogo, Enter procura no gerenciador de pacotes (Search) e, se nem ali houver
	// resultado, instala o próprio nome digitado.
	Search   func(query string) []tools.Entry // nil desliga a busca no repositório
	IsInst   func(pkg string) bool
	Searched string        // busca já feita no repositório (texto exato da consulta)
	Found    []tools.Entry // resultado dessa busca
	Extra    []tools.Entry // tudo o que já foi achado no repositório (para MarkedList)
	Custom   string        // nome digitado para instalar direto

	Keyboard bool // toque desligado para o Android poder abrir o teclado
	Confirm  bool // o 1º toque em Instalar pede um 2º
	CanQuit  bool // mostra o botão Sair ao lado do Voltar (dentro do menu)
	cache    visibleCache
	quitW    int
	backW    int // largura dos botões do rodapé, para o toque
	actionW  int
}

// New cria o modelo.
func New(all []tools.Entry, installed map[string]bool, w, h int) *Model {
	return &Model{All: all, Installed: installed, Marked: map[string]bool{}, W: w, H: h}
}

// Visible devolve as entradas que passam na busca. Sem nada no catálogo, mostra
// o que a busca no repositório achou para essa mesma consulta.
// O resultado é guardado: a tela pergunta várias vezes a cada desenho.
func (m *Model) Visible() []tools.Entry {
	key := visibleKey{string(m.Query), m.Area, m.Searched, len(m.All), len(m.Found)}
	if !m.cache.ok || m.cache.key != key {
		m.cache = visibleCache{true, key, m.filter()}
	}
	return m.cache.list
}

type visibleKey struct {
	query, area, searched string
	all, found            int
}

type visibleCache struct {
	ok   bool
	key  visibleKey
	list []tools.Entry
}

func (m *Model) filter() []tools.Entry {
	f := tools.Filter(m.All, string(m.Query))
	if m.Area != "" {
		f = slices.DeleteFunc(slices.Clone(f), func(e tools.Entry) bool { return e.Group != m.Area })
	}
	if len(f) == 0 && len(m.Query) > 0 && m.Searched == string(m.Query) {
		return m.Found
	}
	return f
}

// NameQuery devolve a consulta como nome de pacote válido ("" se não for).
func (m *Model) NameQuery() string {
	q := strings.ToLower(strings.TrimSpace(string(m.Query)))
	if pm.ValidName(q) {
		return q
	}
	return ""
}

// NoMatch diz se a consulta não achou nada (nem no catálogo nem no repositório).
func (m *Model) NoMatch() bool { return len(m.Query) > 0 && len(m.Visible()) == 0 }

// SearchedRepo diz se a busca no repositório já foi feita para a consulta de agora.
func (m *Model) SearchedRepo() bool { return m.Searched == string(m.Query) }

// searchRepo procura no repositório e guarda o resultado.
func (m *Model) searchRepo() {
	m.Searched = string(m.Query)
	m.Found = nil
	if m.Search == nil || m.NameQuery() == "" {
		return
	}
	for _, e := range m.Search(m.NameQuery()) {
		m.Found = append(m.Found, e)
		if m.IsInst != nil && m.IsInst(e.Pkg) {
			m.Installed[e.Pkg] = true
		}
		dup := false
		for _, x := range m.Extra {
			if x.Pkg == e.Pkg {
				dup = true
				break
			}
		}
		if !dup {
			m.Extra = append(m.Extra, e)
		}
	}
}

// compact: tela baixa (celular deitado com o teclado aberto). Ficam só busca, lista e rodapé.
func (m *Model) compact() bool { return m.H < 10 }

// Rows é quantas linhas da lista cabem na tela.
func (m *Model) Rows() int {
	r := m.H - 5 // título, linha, busca, linha e rodapé
	if m.compact() {
		r = m.H - 2
	}
	if r < 1 {
		r = 1
	}
	return r
}

// searchY, listY e footerY são as linhas da busca, do começo da lista e dos botões.
func (m *Model) searchY() int {
	if m.compact() {
		return 0
	}
	return 2
}

func (m *Model) listY() int {
	return m.searchY() + 1
}

func (m *Model) footerY() int {
	if m.compact() {
		return m.listY() + m.Rows()
	}
	return m.listY() + m.Rows() + 1
}

// listRow é uma linha da lista: um item, ou o título do grupo (item -1).
type listRow struct{ item, group int }

// listRows diz o que aparece em cada linha da lista. View e toque usam o mesmo resultado.
func (m *Model) listRows(vis []tools.Entry) []listRow {
	rows := m.Rows()
	var out []listRow
	for i := m.Offset; i < len(vis) && len(out) < rows; i++ {
		if rows > 1 && (i == m.Offset || vis[i-1].Group != vis[i].Group) {
			if len(out) >= rows-1 && i != m.Offset {
				break
			}
			out = append(out, listRow{-1, i})
			if len(out) >= rows {
				break
			}
		}
		out = append(out, listRow{i, i})
	}
	return out
}

// toggle marca ou desmarca o item (instalados não mudam).
func (m *Model) toggle(pkg string) {
	if m.Installed[pkg] {
		return
	}
	if m.Marked[pkg] {
		delete(m.Marked, pkg)
	} else {
		m.Marked[pkg] = true
	}
}

// tap trata o toque: linha da busca, item da lista ou botão do rodapé.
func (m *Model) tap(x, y int) Action {
	vis := m.Visible()
	confirm := m.Confirm
	m.Confirm = false
	footer := m.footerY()
	switch {
	case y == m.searchY():
		m.Keyboard = true
	case y == footer && x >= 1 && x < 1+m.backW:
		return ActQuit
	case y == footer && m.quitW > 0 && x >= 3+m.backW && x < 3+m.backW+m.quitW:
		return ActExit
	case y == footer && m.actionW > 0 && x >= m.actionX() && x < m.actionX()+m.actionW:
		search := len(m.Marked) == 0 && !m.SearchedRepo() && m.Search != nil
		if !confirm && !search {
			m.Confirm = true
			return ActNone
		}
		return m.Update(Key{Kind: KEnter})
	case y >= m.listY():
		top := m.listY()
		if rows := m.listRows(vis); y-top < len(rows) && rows[y-top].item >= 0 {
			m.Cursor = rows[y-top].item
			m.toggle(vis[m.Cursor].Pkg)
		}
	}
	return ActNone
}

// scroll move a lista sem depender de o cursor chegar à borda.
func (m *Model) scroll(delta int) {
	n := len(m.Visible())
	m.Offset += delta
	if max := n - m.Rows() + 1; m.Offset > max {
		m.Offset = max
	}
	if m.Offset < 0 {
		m.Offset = 0
	}
	if m.Cursor < m.Offset {
		m.Cursor = m.Offset
	}
	last := -1 // o item mais adiante que está na tela
	for _, r := range m.listRows(m.Visible()) {
		if r.item >= 0 {
			last = max(last, r.item)
		}
	}
	if last >= 0 && m.Cursor > last {
		m.Cursor = last
	}
}

// actionX é a coluna onde começa o botão Instalar.
func (m *Model) actionX() int {
	if m.quitW > 0 {
		return 5 + m.backW + m.quitW
	}
	return 3 + m.backW
}

// Update aplica uma tecla ou um toque.
func (m *Model) Update(k Key) Action {
	switch k.Kind {
	case KNone:
		return ActNone
	case KClick:
		return m.tap(k.X, k.Y)
	case KWheelUp:
		m.Confirm = false
		m.scroll(-1)
		return ActNone
	case KWheelDown:
		m.Confirm = false
		m.scroll(1)
		return ActNone
	}
	m.Keyboard, m.Confirm = false, false // uma tecla chegou: o toque volta a valer na hora
	vis := m.Visible()
	switch k.Kind {
	case KCtrlC:
		return ActQuit
	case KEsc:
		if len(m.Query) > 0 {
			m.Query = nil
			m.Cursor, m.Offset = 0, 0
			return ActNone
		}
		return ActQuit
	case KUp:
		m.Cursor--
	case KDown:
		m.Cursor++
	case KPgUp:
		m.Cursor -= m.Rows()
	case KPgDn:
		m.Cursor += m.Rows()
	case KHome:
		m.Cursor = 0
	case KEnd:
		m.Cursor = len(vis) - 1
	case KSpace, KTab:
		if m.Cursor >= 0 && m.Cursor < len(vis) {
			m.toggle(vis[m.Cursor].Pkg)
			m.Cursor++
		}
	case KEnter:
		if len(m.Marked) == 0 && len(vis) == 0 && len(m.Query) > 0 {
			// nada no catálogo: 1º Enter procura no repositório, 2º instala o nome digitado
			if !m.SearchedRepo() && m.Search != nil && m.NameQuery() != "" {
				m.searchRepo()
				m.Cursor, m.Offset = 0, 0
				break
			}
			if q := m.NameQuery(); q != "" {
				m.Custom = q
				return ActInstall
			}
			break
		}
		if len(m.Marked) == 0 && m.Cursor >= 0 && m.Cursor < len(vis) && !m.Installed[vis[m.Cursor].Pkg] {
			m.Marked[vis[m.Cursor].Pkg] = true
		}
		if len(m.Marked) > 0 {
			return ActInstall
		}
	case KBackspace:
		if len(m.Query) > 0 {
			m.Query = m.Query[:len(m.Query)-1]
			m.Cursor, m.Offset = 0, 0
		}
	case KCtrlU:
		m.Query, m.Cursor, m.Offset = nil, 0, 0
	case KRune:
		m.Query = append(m.Query, k.R)
		m.Cursor, m.Offset = 0, 0
	}
	m.clamp(len(m.Visible()))
	return ActNone
}

func (m *Model) clamp(n int) {
	if m.Cursor >= n {
		m.Cursor = n - 1
	}
	if m.Cursor < 0 {
		m.Cursor = 0
	}
	rows := m.Rows()
	if m.Cursor < m.Offset {
		m.Offset = m.Cursor
	}
	if m.Cursor >= m.Offset+rows {
		m.Offset = m.Cursor - rows + 1
	}
	if m.Offset < 0 {
		m.Offset = 0
	}
}

// MarkedList devolve os pacotes marcados (catálogo, depois os achados no repositório)
// ou, se foi pedido o nome digitado, só ele.
func (m *Model) MarkedList() []string {
	if m.Custom != "" {
		return []string{m.Custom}
	}
	var out []string
	seen := map[string]bool{}
	for _, list := range [][]tools.Entry{m.All, m.Extra} {
		for _, e := range list {
			if m.Marked[e.Pkg] && !seen[e.Pkg] {
				seen[e.Pkg] = true
				out = append(out, e.Pkg)
			}
		}
	}
	return out
}
