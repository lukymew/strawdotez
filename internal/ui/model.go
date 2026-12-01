package ui

import (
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
)

// Model é o estado da tela (sem nada de terminal, para ser testável).
type Model struct {
	All       []tools.Entry
	Installed map[string]bool
	Query     []rune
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
}

// New cria o modelo.
func New(all []tools.Entry, installed map[string]bool, w, h int) *Model {
	return &Model{All: all, Installed: installed, Marked: map[string]bool{}, W: w, H: h}
}

// Visible devolve as entradas que passam na busca. Sem nada no catálogo, mostra
// o que a busca no repositório achou para essa mesma consulta.
func (m *Model) Visible() []tools.Entry {
	f := tools.Filter(m.All, string(m.Query))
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

// Rows é quantas linhas da lista cabem na tela (cabeçalho, busca e rodapé ocupam 5).
func (m *Model) Rows() int {
	r := m.H - 5
	if r < 3 {
		r = 3
	}
	return r
}

// Update aplica uma tecla.
func (m *Model) Update(k Key) Action {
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
			p := vis[m.Cursor].Pkg
			if !m.Installed[p] {
				m.Marked[p] = !m.Marked[p]
				if !m.Marked[p] {
					delete(m.Marked, p)
				}
			}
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
