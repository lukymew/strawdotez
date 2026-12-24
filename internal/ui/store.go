package ui

import (
	"strconv"
	"strings"

	"github.com/lukymew/strawdotez/internal/app"
)

// A Loja, como no protótipo: Pacotes (busca, áreas e caixas) e Projetos do GitHub.

// Jeitos de mostrar os pacotes (escolhido em Config, nesta ordem).
const (
	viewList  = ""      // lista com a descrição de todos
	viewShort = "short" // lista com a descrição só do destacado
	viewBoxes = "boxes" // uma caixa por pacote
)

var storeViews = []struct{ id, key string }{
	{viewList, "cfg_store_list"}, {viewShort, "cfg_store_short"}, {viewBoxes, "cfg_store_boxes"},
}

// storeView é o índice da escolha atual; um valor desconhecido vale a lista.
func (a *App) storeView() int {
	for i, v := range storeViews {
		if v.id == a.StoreView {
			return i
		}
	}
	return 0
}

type storePane struct {
	projects bool
	preview  bool   // pacotes marcados esperando Confirmar
	url      string // projeto por URL
	clone    string // projeto esperando Confirmar (endereço)
	cursor   int    // projeto escolhido
}

// packages diz se a tela é a de Pacotes.
func (a *App) packages() bool { return a.inTools() && !a.shop.projects }

func (a *App) segments(p *page) {
	list := []struct{ id, text string }{{"seg:pkg", "📦 " + a.D.M("seg_packages")}, {"seg:proj", "🌐 " + a.D.M("seg_projects")}}
	selected := 0
	if a.shop.projects {
		selected = 1
	}
	if a.Catalog != nil {
		list = append(list, struct{ id, text string }{"seg:prof", "🎭 " + a.D.M("tab_profiles")})
		if a.sub == "profiles" {
			selected = 2
		}
	}
	w := (a.W - 2) / len(list)
	b := block{lines: []string{" ", " ", " "}}
	for n, s := range list {
		border, color := "90", "2"
		if n == selected {
			border, color = "36", "1;36"
		}
		for y, l := range a.Th.box(w, "", border, color, center(a.Th.label(s.text), w-4)) {
			b.lines[y] += l
			b.zones = append(b.zones, zone{1 + n*w, 1 + (n+1)*w, y, s.id})
		}
	}
	p.add(b)
}

func (a *App) viewStore(top int) []string {
	p := &page{}
	if !a.searchMode() {
		a.segments(p)
	}
	if a.shop.projects {
		a.viewProjects(p)
		return a.window(p, top)
	}
	a.viewPackages(p)
	if a.fixedPreview() {
		return a.previewBar(p, top)
	}
	return a.window(p, top)
}

// fixedPreview diz se o botão Prévia fica preso embaixo: há algo marcado, a
// confirmação não está aberta e a tela tem altura para isso.
func (a *App) fixedPreview() bool {
	return len(a.Tools.Marked) > 0 && !a.shop.preview && a.H >= 16
}

// previewBar mostra a página com Prévia e Limpar fixos no rodapé, sem descer a lista.
func (a *App) previewBar(p *page, top int) []string {
	const height = 3
	a.reserve = height
	lines := a.window(p, top)
	a.reserve = 0
	for len(lines) < a.bottom()-height-top {
		lines = append(lines, "")
	}
	bar := &page{}
	a.previewButtons(bar)
	for _, b := range bar.blocks {
		for _, z := range b.zones {
			z.y += top + len(lines)
			a.zones = append(a.zones, z)
		}
		lines = append(lines, b.lines...)
	}
	return lines
}

func (a *App) previewButtons(p *page) {
	n := len(a.Tools.Marked)
	a.buttons(p, button{"preview", "👁 " + a.D.M("preview", n), "32"}, button{"clear", a.D.M("clear"), "37"})
}

// areas são os grupos que existem no catálogo, na ordem em que aparecem.
func areas(m *Model) []string {
	out := []string{""}
	for _, e := range m.All {
		if out[len(out)-1] != e.Group {
			out = append(out, e.Group)
		}
	}
	return out
}

// searchPanel é a caixa "busca e áreas".
func (a *App) searchPanel(p *page) {
	m, w := a.Tools, a.W-6
	query := a.Th.c("2", fill(a.D.M("search_hint"), w-4))
	if len(m.Query) > 0 {
		query = a.Th.c("37", fill(string(m.Query)+"▏", w-4))
	}
	var zones []zone
	body := a.Th.frameBox(w, "", "36", []string{query})
	for y := range body {
		zones = append(zones, zone{3, 3 + w, 1 + y, "search"})
	}
	// as áreas, quebrando de linha
	line, x := "", 0
	flush := func() {
		body = append(body, line+strings.Repeat(" ", max(w-x, 0)))
		line, x = "", 0
	}
	for _, g := range areas(m) {
		name := g
		if g == "" {
			name = a.D.M("all")
		}
		chip := "( " + name + " )"
		if x+cells(chip) > w && x > 0 {
			flush()
		}
		color := "2"
		if g == m.Area {
			color = "1;36"
		}
		zones = append(zones, zone{3 + x, 3 + x + cells(chip), 1 + len(body), "area:" + g})
		line += a.Th.c(color, chip) + " "
		x += cells(chip) + 1
	}
	flush()
	count := a.D.M("pkg_count", len(m.Visible()), len(m.Marked), a.Info.Manager)
	for _, l := range wrap(count, w) {
		body = append(body, a.Th.c("2", fill(l, w)))
	}
	p.add(block{lines: a.panel("🔎 "+a.D.M("search_title"), body), zones: zones})
}

func (a *App) viewPackages(p *page) {
	m := a.Tools
	a.searchPanel(p)
	vis := m.Visible()
	for i, e := range vis {
		head := a.Th.checkMark(m.Installed[e.Pkg], m.Marked[e.Pkg]) + " " + a.Th.label("📦 ") + e.Pkg
		if a.StoreView == viewBoxes {
			a.tagCard(p, "pkg:"+strconv.Itoa(i), i == m.Cursor, " "+e.Group, head, "  "+e.Label())
			continue
		}
		a.pkgRow(p, i, head, e.Group, e.Label())
	}
	if len(vis) == 0 {
		a.hint(p, a.D.M("no_pkg"))
	}
	if m.NoMatch() && m.NameQuery() != "" {
		text := a.D.M("ui_install", 1)
		if !m.SearchedRepo() && m.Search != nil {
			text = a.D.M("ui_search_btn")
		}
		a.buttons(p, button{"repo", text, "36"})
	}
	if !a.fixedPreview() {
		a.previewButtons(p)
	}
	if a.shop.preview {
		a.confirmPanel(p, a.Info.Manager+" "+strings.Join(m.MarkedList(), " "))
	}
}

// pkgRow é um pacote na lista, sem caixa: nome, área e descrição (na lista curta,
// só o destacado mostra a descrição).
func (a *App) pkgRow(p *page, i int, head, area, desc string) {
	w := a.W - 2
	on := i == a.Tools.Cursor
	color := "37"
	if on {
		color = "7"
	}
	name := fill(" "+head, max(w-cells(area)-2, 0))
	b := block{focus: on, lines: []string{" " + a.Th.c(color, name) + " " + a.Th.c("35", area)}}
	if on || a.StoreView != viewShort {
		b.lines = append(b.lines, " "+a.Th.c("2", fill("     "+a.Th.label(desc), w)))
	}
	for y := range b.lines {
		b.zones = append(b.zones, zone{1, 1 + w, y, "pkg:" + strconv.Itoa(i)})
	}
	p.add(b)
}

// checkMark é a bolinha do pacote; com emojis ligados ela ganha cor.
func (t Theme) checkMark(installed, marked bool) string {
	off, on, done := "○", "●", "✔"
	if !t.Plain {
		off, on, done = "⚪", "🟢", "✅"
	}
	switch {
	case installed:
		return done
	case marked:
		return on
	}
	return off
}

// confirmPanel mostra o comando antes de rodar.
func (a *App) confirmPanel(p *page, command string) {
	w := a.W - 6
	var body []string
	for _, l := range append(wrap(a.D.M("would_run"), w), wrap(command, w)...) {
		body = append(body, a.Th.c("2", fill(l, w)))
	}
	p.add(block{lines: a.panel("👁 "+a.D.M("preview_title"), body)})
	a.buttons(p, button{"ok", "✔ " + a.D.M("confirm_yes"), "32"}, button{"cancel", a.D.M("cancel"), "37"})
	p.blocks[len(p.blocks)-1].focus = true
}

func (a *App) viewProjects(p *page) {
	var body []string
	for _, l := range wrap(a.D.M("proj_hint"), a.W-6) {
		body = append(body, a.Th.c("2", fill(l, a.W-6)))
	}
	p.add(block{lines: a.panel("🌐 "+a.D.M("proj_title"), body)})
	for i, pr := range app.Projects {
		icon, who := "🌍 ", a.D.M("community")
		if pr.Owner {
			icon, who = "👤 ", a.D.M("owner")
		}
		url := "proj:" + strconv.Itoa(i)
		a.card(p, url, i == a.shop.cursor, icon+pr.Name, who+" · "+a.D.M("download"))
	}
	field := a.shop.url
	if field == "" {
		field = "https://github.com/…"
	}
	a.card(p, "url", a.shop.cursor == len(app.Projects), "🔗 "+a.D.M("by_url"), field)
	if a.shop.url != "" {
		a.buttons(p, button{"urlgo", "👁 " + a.D.M("preview_title"), "36"})
	}
	if a.shop.clone != "" {
		a.confirmPanel(p, "git clone "+a.shop.clone)
	}
}

// askClone pede a confirmação para baixar, se o endereço valer.
func (a *App) askClone(url string) {
	a.shop.clone = ""
	if app.CloneTarget("/", url) != "" {
		a.shop.clone, a.free = url, false
	}
}

// storeTap trata os toques da Loja.
func (a *App) storeTap(id string) Action {
	m := a.Tools
	kind, arg, _ := strings.Cut(id, ":")
	n, _ := strconv.Atoi(arg)
	switch kind {
	case "seg":
		a.sub, a.scroll, a.free, a.shop = "", 0, false, storePane{projects: arg == "proj"}
		if arg == "prof" {
			a.open("profiles")
		}
	case "search":
		m.Keyboard = true
	case "area":
		m.Area, m.Cursor, a.scroll = arg, 0, 0
	case "pkg":
		m.Cursor, a.shop.preview = n, false
		m.toggle(m.Visible()[n].Pkg)
		a.free = true // o toque não move a tela
	case "clear":
		clear(m.Marked)
		a.shop.preview, m.Custom = false, ""
	case "repo":
		return a.enterPackages()
	case "preview":
		if len(m.Marked) > 0 {
			a.shop.preview, a.free = true, false
		}
	case "cancel":
		a.shop.preview, a.shop.clone, m.Custom = false, "", ""
	case "ok":
		if a.shop.clone != "" {
			a.Run = app.Choice{Clone: a.shop.clone}
			a.shop.clone = ""
			return ActRun
		}
		a.shop.preview = false
		return ActInstall
	case "proj":
		a.shop.cursor = n
		a.askClone("https://github.com/" + app.Projects[n].Name)
	case "url":
		a.shop.cursor = len(app.Projects)
		m.Keyboard = true
	case "urlgo":
		a.askClone(a.shop.url)
	}
	return ActNone
}

// enterPackages é o Enter na busca: procura no repositório ou pede a confirmação.
func (a *App) enterPackages() Action {
	if a.Tools.Update(Key{Kind: KEnter}) == ActInstall {
		a.shop.preview, a.free = true, false
	}
	return ActNone
}

// storeKey trata o teclado na Loja.
func (a *App) storeKey(k Key) Action {
	m := a.Tools
	if a.shop.projects {
		switch {
		case k.Kind == KWheelUp || k.Kind == KWheelDown:
			a.shop.clone = ""
			a.swipe(&a.shop.cursor, len(app.Projects)+1, k) // +1: o cartão "por URL"
		case k.Kind == KRune:
			a.shop.url += string(k.R)
		case k.Kind == KBackspace && a.shop.url != "":
			r := []rune(a.shop.url)
			a.shop.url = string(r[:len(r)-1])
		case k.Kind == KCtrlU:
			a.shop.url = ""
		case k.Kind == KUp:
			a.shop.cursor = max(a.shop.cursor-1, 0)
		case k.Kind == KDown:
			a.shop.cursor = min(a.shop.cursor+1, len(app.Projects))
		case k.Kind == KEnter && a.shop.cursor < len(app.Projects):
			a.askClone("https://github.com/" + app.Projects[a.shop.cursor].Name)
		case k.Kind == KEnter:
			a.askClone(a.shop.url)
		}
		return ActNone
	}
	if k.Kind == KEnter {
		if a.shop.preview {
			return a.storeTap("ok")
		}
		return a.enterPackages()
	}
	a.shop.preview = false
	if k.Kind == KWheelUp || k.Kind == KWheelDown {
		a.swipe(&m.Cursor, len(m.Visible()), k)
		return ActNone
	}
	m.Update(k)
	return ActNone
}
