package ui

import (
	"github.com/lukymew/strawdotez/internal/app"
	"github.com/lukymew/strawdotez/internal/data"
)

// Tela larga: dois painéis. Abaixo disso, um só.
const (
	wideCols = 90
	wideRows = 18
)

// AppInfo é o que a aba Início mostra.
type AppInfo struct {
	Env string
}

type zone struct {
	x0, x1, y int
	id        string
}

// App é o menu com abas (sem terminal, para ser testável).
type App struct {
	D      *data.Data
	Th     Theme
	Info   AppInfo
	W, H   int
	Tab    int
	Cursor int    // botão da aba Início
	Tools  *Model // nil até a aba Ferr. ser aberta
	Open   string // o que abrir fora do menu (quando Update devolve ActOpen)

	// NewTools cria a lista de ferramentas; nil faz a aba abrir fora do menu.
	NewTools   func() *Model
	Backups    Backups // nil esconde o conteúdo da aba Backup
	bkp        backupPane
	Config     Settings // nil: a aba Config abre o menu antigo
	cfg        configPane
	SetEmoji   func(on bool) error
	SetTheme   func(id string) error
	Key, Value string // o que aplicar (quando Update devolve ActApply)
	zones      []zone
	confirm    string            // botão do Início esperando o 2º toque
	seen       map[string]string // escolhas já lidas do arquivo (ver setting)
	Catalog    Catalog           // nil: Loja, Perfis e Scripts abrem o menu antigo
	cat        catalogPane
	typing     typing
	more       int        // item escolhido na aba Mais
	Run        app.Choice // o que executar (quando Update devolve ActRun)
}

// ID devolve a aba atual.
func (a *App) ID() string { return appTabs[a.Tab].ID }

func (a *App) inTools() bool { return a.ID() == "tools" && a.Tools != nil }

func (a *App) wide() bool { return a.W >= wideCols && a.H >= wideRows }

// top é quantas linhas as abas ocupam. Com pouca altura elas somem na lista de
// ferramentas, para sobrar espaço (o botão Voltar continua lá).
func (a *App) top() int {
	if a.inTools() && (a.H < 14 || a.typing.h != 0) {
		return 0
	}
	return a.barHeight()
}

// bodyHeight é o que sobra abaixo das abas.
func (a *App) bodyHeight() int { return max(a.H-a.top(), 1) }

func (a *App) toolsWidth() int {
	if a.wide() {
		return a.W * 3 / 5
	}
	return a.W
}

// Resize guarda o novo tamanho da tela.
func (a *App) Resize(w, h int) {
	a.endTyping(w, h)
	a.W, a.H = w, h
	if a.Tools != nil {
		a.Tools.W, a.Tools.H = a.toolsWidth(), a.bodyHeight()
		if a.typing.h != 0 {
			a.Tools.H = a.typingRows()
		}
		a.Tools.clamp(len(a.Tools.Visible()))
	}
}

// show troca de aba, criando a lista de ferramentas na primeira vez.
func (a *App) show(i int) {
	a.Tab, a.confirm, a.seen = i, "", nil
	a.typing = typing{}
	if a.ID() == "tools" && a.Tools == nil && a.NewTools != nil {
		a.Tools = a.NewTools()
		a.Tools.CanQuit = true
		a.Resize(a.W, a.H)
	}
	if a.ID() == "backup" && a.Backups != nil {
		a.bkp = backupPane{}
		a.reloadBackups()
	}
	if a.ID() == "config" {
		a.cfg = configPane{}
	}
	if a.hasCatalog(a.ID()) {
		a.cat = catalogPane{items: a.Catalog.Items(a.ID())}
	}
}
