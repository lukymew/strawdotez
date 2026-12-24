package ui

import (
	"github.com/lukymew/strawdotez/internal/app"
	"github.com/lukymew/strawdotez/internal/data"
	"time"
)

// Tela larga: dois painéis. Abaixo disso, um só.
const (
	wideCols = 90
	wideRows = 18
)

// AppInfo é o que a aba Início mostra.
type AppInfo struct {
	Env     string
	Manager string // comando que instala pacotes, para a prévia
	Version string // versão do binário ("dev" ou vazio: não aparece)
}

type zone struct {
	x0, x1, y int
	id        string
}

// App é o menu com abas (sem terminal, para ser testável).
type App struct {
	Quiet func(app.Choice) error // roda uma ação sem sair do menu
	flash string                 // aviso curto na linha de dica

	D      *data.Data
	Th     Theme
	Info   AppInfo
	W, H   int
	fullH  int // maior altura já vista nesta largura (tela sem o teclado)
	Tab    int
	Cursor int    // botão da aba Início
	Tools  *Model // nil até a Loja ser aberta
	Open   string // o que abrir fora do menu (quando Update devolve ActOpen)

	// NewTools cria a lista de ferramentas; nil faz a aba abrir fora do menu.
	NewTools       func() *Model
	Backups        Backups // nil esconde o conteúdo da aba Backup
	bkp            backupPane
	Config         Settings // nil: a aba Config abre o menu antigo
	cfg            configPane
	SetEmoji       func(on bool) error
	SetTheme       func(id string) error
	Changes        map[string]string                 // o que aplicar (quando Update devolve ActApply)
	ThemeColors    func(id string) map[string]string // cores de um tema escolhido e não aplicado
	TermColors     func() map[string]string          // cores do Termux para a prévia (nil: sem prévia)
	zones          []zone
	confirm        string    // botão do Início esperando o 2º toque
	read           readCache // o que já foi lido dos arquivos
	Catalog        Catalog   // nil: Loja, Perfis e Scripts abrem o menu antigo
	cat            catalogPane
	cursorAt       int    // item escolhido em Ferramentas e Mais
	sub            string // tela aberta por cima da aba: profiles, scripts ou addons
	over           string // Ferramentas, que se abre por dentro da aba Mais
	shop           storePane
	Repo           Repo // nil: Status, Ger. e Fonte ficam vazias
	files          filesPane
	lists          map[string][]app.File               // listas do chezmoi já lidas
	scroll         int                                 // primeira linha da página mostrada
	free           bool                                // o dedo rolou: a página não segue o cursor
	reserve        int                                 // linhas guardadas embaixo da página (botão fixo)
	Run            app.Choice                          // o que executar (quando Update devolve ActRun)
	Prefetch       bool                                // consultar o Status em segundo plano ao abrir
	SetPrefetch    func(on bool) error                 // grava a escolha
	prefetched     chan statusResult                   // consulta em andamento ou pronta
	InstalledAll   func(pkgs []string) map[string]bool // quais pacotes já estão instalados
	GitSend        bool                                // Salvar e Enviar na aba Fonte
	SetGitSend     func(on bool) error                 // grava a escolha
	Stats          bool                                // indicadores no rodapé
	SetStats       func(on bool) error                 // grava a escolha
	opened         time.Time                           // quando a aba foi aberta (zero: já medido)
	openTime       time.Duration                       // quanto ela levou para aparecer
	SwipeScroll    map[string]bool                     // abas em que arrastar só rola
	SetSwipeScroll func(areas map[string]bool) error
	StoreView      string // viewList, viewShort ou viewBoxes
	SetView        func(view string) error
	Uninstall      Uninstaller // nil: a aba Mais não oferece desinstalar
	rm             uninstallPane
	tourStep       int          // tela da apresentação (0: fechada)
	TourDone       func() error // grava que já foi vista
}

// ID devolve a tela atual: a aba, ou Ferramentas quando aberta por cima de Mais.
func (a *App) ID() string {
	if a.over != "" {
		return a.over
	}
	return appTabs[a.Tab].ID
}

func (a *App) inTools() bool { return a.ID() == "store" && a.sub == "" && a.Tools != nil }

func (a *App) wide() bool { return a.W >= wideCols && a.H >= wideRows }

// top é quantas linhas as abas ocupam. Com o teclado aberto ou pouca altura elas
// somem na lista de pacotes, para sobrar espaço (o botão Voltar continua lá).
func (a *App) top() int {
	if a.searchMode() || a.compactStore() || a.inTools() && a.H < 14 {
		return 0
	}
	return a.barHeight()
}

// bodyHeight é o que sobra abaixo das abas.
func (a *App) bodyHeight() int { return max(a.H-a.top(), 1) }

// keyboardRows: quantas linhas a tela precisa perder para ser o teclado, e não só
// uma fileira de botões do Termux.
const keyboardRows = 8

func (a *App) keyboardOpen() bool { return a.fullH-a.H >= keyboardRows }

// Resize guarda o novo tamanho da tela.
func (a *App) Resize(w, h int) {
	if w != a.W { // girou o aparelho ou mudou o zoom
		a.fullH = 0
	}
	a.fullH = max(a.fullH, h)
	a.W, a.H = w, h
	if a.Tools != nil {
		a.Tools.W, a.Tools.H = a.W, a.bodyHeight()
		a.Tools.clamp(len(a.Tools.Visible()))
	}
}

// show troca de aba.
func (a *App) show(i int) {
	if i != a.Tab {
		a.cursorAt, a.scroll, a.shop = 0, 0, storePane{}
		a.cfg = configPane{closed: map[string]bool{"swipe": true}} // longo: abre só quando pedem
	} else {
		delete(a.lists, a.ID()) // tocar de novo na aba relê
		if a.ID() == "status" {
			a.dropPrefetch()
		}
	}
	a.opened = time.Now()
	a.over = ""
	a.Tab, a.sub, a.confirm, a.read, a.free = i, "", "", readCache{}, false
	switch id := a.ID(); {
	case id == "store" && a.Tools == nil && a.NewTools != nil:
		a.Tools = a.NewTools()
		a.Tools.CanQuit = true
		a.Tools.W, a.Tools.H = a.W, a.bodyHeight()
	case id == "backup" && a.Backups != nil:
		a.bkp = backupPane{}
		a.reloadBackups()
	case id == "config" && a.Catalog != nil: // reler não perde as escolhas
		a.cfg.addons = a.Catalog.Items("store")
	case isFiles(id):
		a.loadFiles()
	}
}

// reload relê a tela atual, depois de rodar algo fora do menu.
func (a *App) reload() {
	sub, over := a.sub, a.over
	a.lists = nil // o que rodou pode ter mudado os arquivos
	a.show(a.Tab)
	a.over = over
	if sub != "" {
		a.open(sub)
	}
}

// open mostra uma tela por cima da aba (perfis, scripts ou addons).
func (a *App) open(sub string) {
	a.sub, a.scroll, a.free, a.confirm = sub, 0, false, ""
	a.cat = catalogPane{items: a.Catalog.Items(a.catID())}
	if sub == "profiles" && a.InstalledAll != nil { // um perfil seu pode ter pacotes de fora do catálogo
		var all []string
		for _, it := range a.cat.items {
			all = append(all, it.Pkgs...)
		}
		a.cat.installed = a.InstalledAll(all)
	}
}
