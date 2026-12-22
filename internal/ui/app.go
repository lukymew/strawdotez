package ui

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/lukymew/strawdotez/internal/app"
	"github.com/lukymew/strawdotez/internal/data"
	"github.com/lukymew/strawdotez/internal/tools"
)

// Tela larga: dois painéis. Abaixo disso, um só.
const (
	wideCols = 90
	wideRows = 18
)

type appTab struct {
	ID, Key string
}

// appTabs são as abas do menu. Só "home" e "tools" são telas em Go; as outras abrem
// o menu antigo e voltam.
var appTabs = []appTab{
	{"home", "tab_home"}, {"tools", "tab_tools"}, {"store", "tab_store"},
	{"profiles", "tab_profiles"}, {"scripts", "tab_scripts"}, {"config", "tab_config"},
	{"backup", "tab_backup"}, {"about", "tab_more"},
}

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
	confirm    string  // botão do Início esperando o 2º toque
	Catalog    Catalog // nil: Loja, Perfis e Scripts abrem o menu antigo
	cat        catalogPane
	Run        app.Choice // o que executar (quando Update devolve ActRun)
}

// ID devolve a aba atual.
func (a *App) ID() string { return appTabs[a.Tab].ID }

func (a *App) inTools() bool { return a.ID() == "tools" && a.Tools != nil }

func (a *App) wide() bool { return a.W >= wideCols && a.H >= wideRows }

var tabIcons = map[string]string{"home": "🏠", "tools": "🔨", "store": "📦", "profiles": "🎭",
	"scripts": "📜", "config": "🔧", "backup": "💾", "about": "💬"}

// titleBar: a barra de cima do protótipo, quando há altura.
func (a *App) titleBar() bool { return a.H >= 24 && a.W >= 30 }

// tallTabs: abas com ícone em cima do nome.
func (a *App) tallTabs() bool { return !a.Th.Plain && a.boxedTabs() && a.H >= 36 }

// barRows distribui as abas em linhas: blocos iguais quando a largura deixa.
func (a *App) barRows() [][]int {
	if cw := a.cellWidth(); cw > 0 {
		var rows [][]int
		for i := range appTabs {
			if i%(a.W/cw) == 0 {
				rows = append(rows, nil)
			}
			rows[len(rows)-1] = append(rows[len(rows)-1], i)
		}
		return rows
	}
	var rows [][]int
	var row []int
	used := 0
	for i, t := range appTabs {
		n := cells(a.D.M(t.Key)) + 3
		if len(row) > 0 && used+n > a.W {
			rows, row, used = append(rows, row), nil, 0
		}
		row = append(row, i)
		used += n
	}
	return append(rows, row)
}

// cellWidth é a largura de cada bloco (8 ou 4 por linha); 0 se não couber.
func (a *App) cellWidth() int {
	longest := 0
	for _, t := range appTabs {
		longest = max(longest, cells(a.D.M(t.Key)))
	}
	for _, n := range []int{len(appTabs), len(appTabs) / 2} {
		if cw := a.W / n; cw >= longest+2 {
			return cw
		}
	}
	return 0
}

// boxedTabs: abas arredondadas. Com duas linhas de abas pedem 18 de altura; com uma só, 12.
func (a *App) boxedTabs() bool {
	cw := a.cellWidth()
	return cw > 0 && (a.H >= 18 || a.H >= 12 && a.W/cw >= len(appTabs))
}

// barHeight é quantas linhas as abas e o separador ocupam.
func (a *App) barHeight() int {
	n := len(a.barRows()) + 1
	if a.boxedTabs() {
		n = 3 * len(a.barRows())
	}
	if a.tallTabs() {
		n += len(a.barRows())
	}
	if a.titleBar() {
		n++
	}
	return n
}

// tabBar desenha as abas e marca onde tocar.
func (a *App) tabBar() []string {
	var lines []string
	cw := a.cellWidth()
	if a.titleBar() {
		lines = append(lines, " "+a.Th.c("31", "●")+" "+a.Th.c("33", "●")+" "+a.Th.c("32", "●")+
			a.Th.c("2", center("strawdotez — ~", a.W-8)))
	}
	for _, row := range a.barRows() {
		if a.boxedTabs() {
			boxes := make([]string, 3)
			if a.tallTabs() {
				boxes = make([]string, 4)
			}
			for n, i := range row {
				border, text := "90", "2"
				if i == a.Tab {
					border, text = "36", "7"
				}
				var body []string
				if a.tallTabs() {
					body = append(body, a.Th.c(text, center(tabIcons[appTabs[i].ID], cw-2)))
				}
				body = append(body, a.Th.c(text, center(a.D.M(appTabs[i].Key), cw-2)))
				for l, s := range a.Th.bubble(cw, border, body) {
					boxes[l] += s
					a.zones = append(a.zones, zone{n * cw, (n + 1) * cw, len(lines) + l, appTabs[i].ID})
				}
			}
			lines = append(lines, boxes...)
			continue
		}
		line, x := "", 0
		for _, i := range row {
			label := " " + clip(a.D.M(appTabs[i].Key), a.W-3) + " "
			if cw > 0 {
				label = center(a.D.M(appTabs[i].Key), cw-1)
			}
			a.zones = append(a.zones, zone{x, x + cells(label), len(lines), appTabs[i].ID})
			x += cells(label) + 1
			if i == a.Tab {
				line += a.Th.c("7", label) + " "
			} else {
				line += a.Th.c("36", label) + " "
			}
		}
		lines = append(lines, line)
	}
	if !a.boxedTabs() {
		lines = append(lines, a.Th.c("90", strings.Repeat("─", a.W)))
	}
	return lines
}

// top é quantas linhas as abas ocupam. Com pouca altura elas somem na lista de
// ferramentas, para sobrar espaço (o botão Voltar continua lá).
func (a *App) top() int {
	if a.inTools() && a.H < 14 {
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
	a.W, a.H = w, h
	if a.Tools != nil {
		a.Tools.W, a.Tools.H = a.toolsWidth(), a.bodyHeight()
		a.Tools.clamp(len(a.Tools.Visible()))
	}
}

// show troca de aba, criando a lista de ferramentas na primeira vez.
func (a *App) show(i int) {
	a.Tab, a.confirm = i, ""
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

// activate abre uma aba ou um botão pelo ID.
func (a *App) activate(id string) Action {
	if id == "quit" {
		return ActQuit
	}
	for i, t := range appTabs {
		if t.ID == id && (id == "home" || id == "tools" && a.NewTools != nil || id == "backup" && a.Backups != nil || id == "config" && a.Config != nil || a.hasCatalog(id) && t.ID == id) {
			a.show(i)
			return ActNone
		}
	}
	a.Open = id
	return ActOpen
}

// Update aplica uma tecla ou um toque.
func (a *App) Update(k Key) Action {
	switch k.Kind {
	case KNone:
		return ActNone
	case KCtrlC:
		return ActQuit
	case KLeft:
		a.show((a.Tab + len(appTabs) - 1) % len(appTabs))
		return ActNone
	case KRight:
		a.show((a.Tab + 1) % len(appTabs))
		return ActNone
	case KClick:
		for _, z := range a.zones {
			if k.Y == z.y && k.X >= z.x0 && k.X < z.x1 {
				if n, ok := strings.CutPrefix(z.id, "item:"); ok {
					i, _ := strconv.Atoi(n)
					if a.ID() == "config" {
						return a.chooseConfig(i)
					}
					if a.hasCatalog(a.ID()) {
						return a.chooseCatalog(i)
					}
					a.chooseBackup(i)
					return ActNone
				}
				if i, ok := homeID(z.id); ok {
					return a.pressHome(i)
				}
				return a.activate(z.id)
			}
		}
		top := a.top()
		if !a.inTools() || k.Y < top || k.X >= a.toolsWidth() {
			return ActNone
		}
		k.Y -= top
	}
	if a.inTools() {
		act := a.Tools.Update(k)
		if act == ActExit { // botão Sair
			return ActQuit
		}
		if act == ActQuit { // Voltar ou Esc: volta ao Início
			a.show(0)
			return ActNone
		}
		return act
	}
	switch k.Kind {
	case KEsc:
		if a.hasCatalog(a.ID()) && a.cat.open > 0 {
			a.closeItem()
			return ActNone
		}
		if a.ID() == "config" && a.cfg.key != "" {
			a.leaveOption()
			return ActNone
		}
		if a.Tab == 0 {
			if a.confirm != "" { // Esc cancela a confirmação
				a.confirm = ""
				return ActNone
			}
			return ActQuit
		}
		a.show(0)
		return ActNone
	}
	if a.ID() == "backup" && a.Backups != nil && k.Kind != KRune {
		a.updateBackup(k)
		return ActNone
	}
	if a.hasCatalog(a.ID()) && k.Kind != KRune {
		return a.updateCatalog(k)
	}
	if a.ID() == "config" && a.Config != nil && k.Kind != KRune {
		return a.updateConfig(k)
	}
	switch k.Kind {
	case KRune:
		if k.R == 'q' {
			return ActQuit
		}
	case KUp, KWheelUp:
		if a.Cursor > 0 {
			a.Cursor--
		}
		a.confirm = ""
	case KDown, KTab, KWheelDown:
		if a.Cursor < len(homeButtons)-1 {
			a.Cursor++
		}
		a.confirm = ""
	case KEnter, KSpace:
		if a.Tab == 0 {
			return a.pressHome(a.Cursor)
		}
		return a.activate(a.ID())
	}
	return ActNone
}

// hasFooter: toda aba fora o Início tem Voltar e Sair embaixo (a lista de ferramentas
// já tem os seus).
func (a *App) hasFooter() bool { return a.Tab != 0 && !a.inTools() }

func (a *App) addFooter(lines []string) []string {
	line, x := " ", 1
	for _, b := range []struct{ id, key, color string }{{"home", "ui_back", "36"}, {"quit", "quit_btn", "31"}} {
		label := "[ " + a.D.M(b.key) + " ]"
		a.zones = append(a.zones, zone{x, x + cells(label), len(lines), b.id})
		if b.id != "home" {
			line += "  "
		}
		line += a.Th.c(b.color, label)
		x += cells(label) + 2
	}
	return append(lines, line)
}

// bottom é a primeira linha depois da área do conteúdo.
func (a *App) bottom() int {
	if a.hasFooter() {
		return a.H - 1
	}
	return a.H
}

// View monta a tela inteira: abas, linha e o conteúdo da aba.
func (a *App) View() string {
	a.zones = a.zones[:0]
	var lines []string
	if a.top() > 0 {
		lines = a.tabBar()
	}
	switch {
	case a.inTools():
		lines = append(lines, a.viewTools()...)
	case a.Tab == 0:
		lines = append(lines, a.viewHome(len(lines))...)
	case a.ID() == "backup" && a.Backups != nil:
		lines = append(lines, a.viewBackup(len(lines))...)
	case a.hasCatalog(a.ID()):
		lines = append(lines, a.viewCatalog(len(lines))...)
	case a.ID() == "config" && a.Config != nil:
		title := ""
		if a.cfg.key != "" {
			title = a.D.M("cfg_" + a.cfg.key)
		}
		lines = append(lines, a.listView(len(lines), title, a.configItems(), a.cfg.cursor)...)
	default:
		label := "[ " + a.D.M("open_btn") + " ]"
		a.zones = append(a.zones, zone{1, 1 + cells(label), len(lines) + 1, a.ID()})
		lines = append(lines, "", " "+a.Th.c("1;33", label))
	}
	if a.hasFooter() {
		for len(lines) < a.H-1 {
			lines = append(lines, "")
		}
		lines = a.addFooter(lines[:max(a.H-1, 0)])
	}
	for len(lines) < a.H {
		lines = append(lines, "")
	}
	// nunca passar da altura: a tela rolaria e o toque cairia no lugar errado
	lines = lines[:max(a.H, 1)]
	for i := range lines {
		lines[i] = a.Th.paint(lines[i], a.W)
	}
	return strings.Join(lines, "\n")
}

var logo = []string{
	"█████ █████ ████   ███  █   █",
	"█       █   █   █ █   █ █   █",
	"█████   █   ████  █████ █ █ █",
	"    █   █   █  █  █   █ ██ ██",
	"█████   █   █   █ █   █ █   █",
}

// viewTools mostra a lista e, em tela larga, o detalhe do item ao lado.
func (a *App) viewTools() []string {
	left := strings.Split(View(a.Tools, a.D, a.Th), "\n")
	if !a.wide() {
		return left
	}
	w := a.W - a.toolsWidth() - 3
	var right []string
	if vis := a.Tools.Visible(); a.Tools.Cursor < len(vis) {
		e := vis[a.Tools.Cursor]
		right = []string{"", a.Th.c("1;36", clip(e.Pkg, w)), clip(a.Th.label(e.Label()), w), "",
			a.Th.c("2", clip(detailState(a.Tools, e), w))}
	}
	for len(right) < len(left) { // o divisor vai até o fim
		right = append(right, "")
	}
	for i := range right {
		right[i] = "│ " + right[i]
	}
	return columns(left, right, a.toolsWidth())
}

func detailState(m *Model, e tools.Entry) string {
	switch {
	case m.Installed[e.Pkg]:
		return "✔ " + e.Module
	case m.Marked[e.Pkg]:
		return "● " + e.Module
	}
	return e.Module
}

var ansi = regexp.MustCompile("\x1b\\[[0-9;]*m")

// columns junta duas colunas; a da esquerda é completada até a largura w.
func columns(left, right []string, w int) []string {
	var out []string
	for i := 0; i < len(left) || i < len(right); i++ {
		l := ""
		if i < len(left) {
			l = left[i]
		}
		if i < len(right) {
			pad := w - cells(ansi.ReplaceAllString(l, ""))
			if pad < 0 {
				pad = 0
			}
			l += strings.Repeat(" ", pad) + right[i]
		}
		out = append(out, l)
	}
	return out
}

// AppHooks liga o menu ao resto do programa.
type AppHooks struct {
	Tools    []tools.Entry
	Hooks    *Hooks // nil: a aba Ferr. abre fora do menu
	Open     OpenFunc
	Backups  Backups
	Config   Settings
	SetEmoji func(on bool) error
	SetTheme func(id string) error
	// Apply aplica uma opção (mostra a saída); Reload relê os textos depois.
	Apply   func(key, value string) error
	Reload  func() (*data.Data, error)
	Catalog Catalog
	// Exec executa a ação escolhida no catálogo (mostrando a saída).
	Exec func(app.Choice) error
}

// RunApp mostra o menu até o usuário sair. Devolve o código de saída.
func RunApp(d *data.Data, info AppInfo, th Theme, h AppHooks) int {
	fd := int(os.Stdin.Fd())
	w, rows := Size(fd)
	a := &App{D: d, Th: th, Info: info, W: w, H: rows, Backups: h.Backups, Config: h.Config, SetEmoji: h.SetEmoji, SetTheme: h.SetTheme, Catalog: h.Catalog}
	if h.Hooks != nil {
		a.NewTools = func() *Model { return newToolsModel(h.Tools, *h.Hooks, a.toolsWidth(), a.bodyHeight()) }
	}
	var pause func() bool
	var paused *Model
	for {
		act, err := loop(fd,
			func(w, h int) bool {
				if w == a.W && h == a.H {
					return false
				}
				a.Resize(w, h)
				return true
			},
			a.View,
			a.Update,
			func() bool {
				if !a.inTools() {
					return true
				}
				if paused != a.Tools {
					paused, pause = a.Tools, keyboardPause(a.Tools, time.Now)
				}
				return pause()
			})
		if err != nil {
			fmt.Fprintln(os.Stderr, "straw:", err)
			return 1
		}
		switch act {
		case ActInstall:
			pk := a.Tools.MarkedList()
			fmt.Println(d.M("installing", strings.Join(pk, " ")))
			if err := h.Hooks.Install(pk); err != nil {
				fmt.Println(d.M("failed"), err)
			} else {
				fmt.Println(d.M("done"))
			}
			fmt.Print(d.M("continue") + " ")
			var b [1]byte
			syscall.Read(fd, b[:])
			a.Tools = nil
			a.show(a.Tab)
		case ActApply:
			fmt.Println(d.M("cfg_applying"))
			if err := h.Apply(a.Key, a.Value); err != nil {
				fmt.Println(d.M("cfg_noapply"))
				fmt.Println(err)
			} else {
				fmt.Println(d.M("cfg_restart"))
			}
			fmt.Print(d.M("continue") + " ")
			var b [1]byte
			syscall.Read(fd, b[:])
			if nd, err := h.Reload(); err == nil {
				d, a.D = nd, nd // o idioma pode ter mudado
			}
		case ActRun:
			if err := h.Exec(a.Run); err != nil {
				fmt.Println(d.M("failed"), err)
			}
			fmt.Print("\n" + d.M("continue") + " ")
			var b [1]byte
			syscall.Read(fd, b[:])
			if nd, err := h.Reload(); err == nil {
				d, a.D = nd, nd
			}
			a.Tools = nil // pode ter instalado algo
			a.show(a.Tab)
		case ActOpen:
			if err := h.Open(a.Open); err != nil {
				fmt.Fprintln(os.Stderr, "straw:", err)
			}
			a.Tab = 0
			if nd, err := h.Reload(); err == nil {
				d, a.D = nd, nd // atualizar e aplicar podem trocar os textos
			}
		default:
			return 0
		}
		a.Resize(Size(fd))
	}
}
