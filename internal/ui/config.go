package ui

import (
	"maps"
	"strconv"
	"strings"

	"github.com/lukymew/strawdotez/internal/app"
)

// A aba Config, como no protótipo: grupos que abrem e fecham, opções em botões (o toque
// passa para o próximo valor, Aplicar grava) e os extras do shell com ON/OFF.

// Settings é o que a aba Config precisa (feito por app.Config).
type Settings interface {
	Keys() []string
	Get(key string) string
	Options(key string) []app.Option
}

// ActApply: aplicar as opções escolhidas (App.Changes).
const ActApply Action = 101

type configPane struct {
	logos   bool // lista de logos aberta
	cursor  int
	closed  map[string]bool   // grupos fechados
	pending map[string]string // valores escolhidos e ainda não aplicados
	addons  []app.Item
}

type cfgCell struct{ id, text, color string }

type cfgGroup struct {
	id, title string
	cells     []cfgCell
	wide      bool // uma opção por linha
}

// configKeys diz o grupo e o ícone de cada opção do chezmoi.
var configKeys = []struct{ key, group, icon string }{
	{"shell", "look", "🐚"}, {"theme", "look", "🎨"}, {"font", "look", "🔤"},
	{"logo", "look", "🌄"}, {"prompt", "look", "💬"}, {"lang", "look", "🌐"},
	{"device", "look", "📱"}, {"banner", "behavior", "📢"}, {"hushlogin", "behavior", "🤫"},
	{"keyboard", "behavior", "🔠"},
}

// value mostra o valor de uma opção em texto legível.
func (a *App) value(key, v string) string {
	switch v {
	case "true":
		return a.D.M("cfg_on")
	case "false":
		return a.D.M("cfg_off")
	}
	for _, o := range a.options(key) {
		if o.Value == v {
			return o.Name
		}
	}
	return v
}

// chosen é o valor mostrado: o escolhido agora ou o que está gravado.
func (a *App) chosen(key string) (string, bool) {
	if v, ok := a.cfg.pending[key]; ok {
		return v, true
	}
	return a.setting(key), false
}

func (a *App) optionCell(key, icon string) cfgCell {
	v, changed := a.chosen(key)
	c := cfgCell{id: "key:" + key, text: icon + " " + a.D.M("cfg_b_"+key) + ": " + a.value(key, v), color: "37"}
	if changed {
		c.text, c.color = c.text+" •", "33"
	}
	return c
}

// configGroups monta a tela; só entra o que existe neste ambiente.
func (a *App) configGroups() []cfgGroup {
	has := map[string]bool{}
	for _, k := range a.Config.Keys() {
		has[k] = true
	}
	look := cfgGroup{id: "look", title: "🎨 " + a.D.M("cfg_group_look")}
	behavior := cfgGroup{id: "behavior", title: "🧩 " + a.D.M("cfg_group_behavior")}
	for _, k := range configKeys {
		switch {
		case !has[k.key]:
		case k.key == "logo":
			look.cells = append(look.cells, a.logoCells(k.icon)...)
		case k.group == "look":
			look.cells = append(look.cells, a.optionCell(k.key, k.icon))
		default:
			behavior.cells = append(behavior.cells, a.optionCell(k.key, k.icon))
		}
	}
	look.cells = append(look.cells, cfgCell{"menutheme",
		"🎯 " + a.D.M("cfg_b_menu") + ": " + PaletteByID(a.Th.Palette.ID).Name, "37"})
	state := a.D.M("cfg_off")
	if !a.Th.Plain {
		state = a.D.M("cfg_on")
	}
	view := a.D.M(storeViews[a.storeView()].key)
	look.cells = append(look.cells, cfgCell{"storeview", "📦 " + a.D.M("cfg_b_store") + ": " + view, "37"})
	extras := cfgGroup{id: "extras", title: "🔧 " + a.D.M("cfg_group_extras"), cells: []cfgCell{
		{"emoji", "🔣 " + a.D.M("cfg_emoji") + ": " + state, "37"},
		{"more", "👤 " + a.D.M("cfg_b_more"), "37"},
	}}
	out := []cfgGroup{look}
	if len(behavior.cells) > 0 {
		out = append(out, behavior)
	}
	out = append(out, extras, a.swipeGroup())
	stats := a.D.M("cfg_off")
	if a.Stats {
		stats = a.D.M("cfg_on")
	}
	prefetch := a.D.M("cfg_off")
	if a.Prefetch {
		prefetch = a.D.M("cfg_on")
	}
	send := a.D.M("cfg_off")
	if a.GitSend {
		send = a.D.M("cfg_on")
	}
	out = append(out, cfgGroup{id: "advanced", title: "⚙ " + a.D.M("cfg_group_advanced"), cells: []cfgCell{
		{"stats", "📊 " + a.D.M("cfg_b_stats") + ": " + stats, "37"},
		{"prefetch", "⏳ " + a.D.M("cfg_b_prefetch") + ": " + prefetch, "37"},
		{"gitsend", "⇡ " + a.D.M("cfg_b_gitsend") + ": " + send, "37"},
	}})
	if len(a.cfg.addons) > 0 {
		out = append(out, a.addonGroup())
	}
	return out
}

func (a *App) addonGroup() cfgGroup {
	g := cfgGroup{id: "addons", title: "🧩 " + a.D.M("title_addons"), wide: true}
	var create []cfgCell
	for i, it := range a.cfg.addons {
		c := cfgCell{id: "addon:" + strconv.Itoa(i), text: "➕ " + a.D.M("store_new"), color: "36"}
		if it.On != nil {
			c.text, c.color = "⚪ "+it.Title+" · OFF", "31"
			if *it.On {
				c.text, c.color = "✅ "+it.Title+" · ON", "32"
			}
		}
		if it.On == nil {
			create = append(create, c) // "criar o meu" fica por último, como no protótipo
			continue
		}
		g.cells = append(g.cells, c)
	}
	g.cells = append(g.cells, create...)
	return g
}

// configIDs é a ordem em que o destaque anda.
func (a *App) configIDs() []string { return a.idsOf(a.configGroups()) }

func (a *App) idsOf(groups []cfgGroup) []string {
	var out []string
	for _, g := range groups {
		out = append(out, "group:"+g.id)
		if a.cfg.closed[g.id] {
			continue
		}
		for _, c := range g.cells {
			out = append(out, c.id)
		}
	}
	return append(out, "apply", "cfgback")
}

// configRow desenha botões lado a lado. edge é a borda do grupo em volta ("" = sem).
func (a *App) configRow(cells []cfgCell, widths []int, focused, edge string) block {
	b := block{lines: []string{"", "", ""}}
	x := 1
	if edge != "" {
		side := a.Th.c("90", "│") + " "
		b.lines = []string{side, side, side}
		x += 2
	}
	for n, c := range cells {
		w, border, color := widths[n], "90", c.color
		if c.id == focused {
			border, color, b.focus = "36", "1;36", true
		}
		for y, l := range a.Th.box(w, "", border, color, center(a.Th.label(c.text), w-4)) {
			b.lines[y] += l
			b.zones = append(b.zones, zone{x, x + w, y, "cfg:" + c.id})
		}
		x += w
	}
	for y := range b.lines {
		if edge != "" {
			b.lines[y] += strings.Repeat(" ", max(a.W-5-x+2, 0)) + " " + a.Th.c("90", "│")
		}
		b.lines[y] = " " + b.lines[y]
	}
	return b
}

// addGroup põe o grupo na página: cabeçalho e os botões, dois por linha quando cabem.
func (a *App) addGroup(p *page, g cfgGroup, focused string) {
	w := a.W - 2
	arrow, color := "▾", "36"
	if a.cfg.closed[g.id] {
		arrow = "▸"
	}
	on := focused == "group:"+g.id
	if on {
		color = "1;36"
	}
	title := clip(a.Th.label(g.title), w-6)
	head := block{focus: on, lines: []string{
		" " + a.Th.c("90", "╭"+strings.Repeat("─", w-2)+"╮"),
		" " + a.Th.c("90", "│") + " " + a.Th.c(color, fill(title, w-6)+" "+arrow) + " " + a.Th.c("90", "│"),
	}}
	for y := range 2 {
		head.zones = append(head.zones, zone{1, 1 + w, y, "cfg:group:" + g.id})
	}
	p.add(head)
	var preview []string
	if g.id == "look" && !a.cfg.closed[g.id] {
		preview = a.previewBlock(w)
	}
	// a prévia vem logo abaixo do botão do tema (e aparece junto quando ele está destacado)
	add := func(cells []cfgCell, widths []int) {
		row := a.configRow(cells, widths, focused, "│")
		for _, c := range cells {
			if c.id == "key:theme" {
				row.lines = append(row.lines, preview...)
				preview = nil
			}
		}
		for _, c := range cells { // a prévia do logo fica embaixo da lista
			if c.id == "logonew" {
				row.lines = append(row.lines, a.logoPreview(w)...)
			}
		}
		p.add(row)
	}
	if !a.cfg.closed[g.id] {
		inner := w - 4
		half := inner / 2
		fits := func(c cfgCell) bool {
			return !g.wide && !hasArrows(c.id) && !strings.HasPrefix(c.id, "logo") && cells(a.Th.label(c.text)) <= half-4
		}
		for i := 0; i < len(g.cells); i++ {
			c := g.cells[i]
			if i+1 < len(g.cells) && fits(c) && fits(g.cells[i+1]) {
				add(g.cells[i:i+2], []int{half, inner - half})
				i++
				continue
			}
			if hasArrows(c.id) { // setas para voltar e avançar nos temas
				const side = 5
				add([]cfgCell{{"prev:" + c.id, "‹", "37"}, c, {"next:" + c.id, "›", "37"}}, []int{side, inner - 2*side, side})
				continue
			}
			add(g.cells[i:i+1], []int{inner})
		}
		if preview != nil { // sem botão de tema, fica no fim do grupo
			p.add(block{lines: preview})
		}
	}
	p.text(" " + a.Th.c("90", "╰"+strings.Repeat("─", w-2)+"╯"))
}

// configWidth é a largura máxima das caixas da Config.
const configWidth = 60

func (a *App) viewConfig(top int) []string {
	p := &page{}
	groups := a.configGroups()
	ids := a.idsOf(groups)
	a.cfg.cursor = min(a.cfg.cursor, len(ids)-1)
	focused := ids[a.cfg.cursor]
	for _, g := range groups {
		a.addGroup(p, g, focused)
	}
	apply := cfgCell{"apply", "✔ " + a.D.M("cfg_apply_all"), "32"}
	if n := len(a.cfg.pending); n > 0 {
		apply.text += " (" + strconv.Itoa(n) + ")"
	}
	half := (a.W - 2) / 2
	p.add(a.configRow([]cfgCell{apply, {"cfgback", "← " + a.D.M("ui_back"), "37"}},
		[]int{half, a.W - 2 - half}, focused, ""))
	return a.enterButton(p, top)
}

// enterButton mostra a página com um botão Enter fixo embaixo, para escolher a opção
// destacada sem subir o dedo. Em tela baixa o botão não entra.
func (a *App) enterButton(p *page, top int) []string {
	if a.H < 16 || a.SwipeScroll["config"] { // rolando livre, o destaque pode estar fora da tela
		return a.window(p, top)
	}
	const height = 3
	a.reserve = height
	lines := a.window(p, top)
	a.reserve = 0
	for len(lines) < a.bottom()-height-top {
		lines = append(lines, "")
	}
	y, w := top+len(lines), a.W-2
	for n := range height {
		a.zones = append(a.zones, zone{1, 1 + w, y + n, "enter"})
	}
	return append(lines, prefix(a.Th.box(w, "", "36", "1;36", center("⏎ Enter", w-4)))...)
}

// hasArrows diz se a opção tem setas de voltar e avançar.
func hasArrows(id string) bool { return id == "key:theme" || id == "key:font" || id == "menutheme" }

// configTap trata o toque (ou Enter) num item da tela.
func (a *App) configTap(id string) Action {
	p := &a.cfg
	step := 1
	if target, ok := strings.CutPrefix(id, "prev:"); ok {
		id, step = target, -1
	} else if target, ok := strings.CutPrefix(id, "next:"); ok {
		id = target // o destaque fica na opção, não na seta
	}
	for i, other := range a.configIDs() {
		if other == id {
			p.cursor = i
		}
	}
	kind, arg, _ := strings.Cut(id, ":")
	switch kind {
	case "group":
		if p.closed == nil {
			p.closed = map[string]bool{}
		}
		p.closed[arg] = !p.closed[arg]
	case "key":
		a.cycle(arg, step)
	case "menutheme": // vale na hora
		next := PaletteByID(a.Th.Palette.ID).next()
		if step < 0 {
			next = PaletteByID(a.Th.Palette.ID).prev()
		}
		if a.SetTheme != nil && a.SetTheme(next.ID) == nil {
			a.Th.Palette = next
		}
	case "emoji": // vale na hora
		if a.SetEmoji != nil && a.SetEmoji(a.Th.Plain) == nil {
			a.Th.Plain = !a.Th.Plain
		}
	case "storeview": // vale na hora
		next := storeViews[(a.storeView()+1)%len(storeViews)].id
		if a.SetView != nil && a.SetView(next) == nil {
			a.StoreView = next
		}
	case "swipe":
		a.toggleSwipe(arg)
	case "gitsend":
		if a.SetGitSend != nil && a.SetGitSend(!a.GitSend) == nil {
			a.GitSend = !a.GitSend
		}
	case "stats": // vale na hora
		if a.SetStats != nil && a.SetStats(!a.Stats) == nil {
			a.Stats = !a.Stats
		}
	case "prefetch": // vale na próxima abertura
		if a.SetPrefetch != nil && a.SetPrefetch(!a.Prefetch) == nil {
			a.Prefetch = !a.Prefetch
		}
	case "logolist":
		p.logos = !p.logos
	case "logo":
		a.pickLogo(arg)
	case "logonew":
		a.Open = "logo-new"
		return ActOpen
	case "logoedit":
		current, _ := a.chosen("logo")
		a.Open = "logo-edit:" + current
		return ActOpen
	case "more":
		a.Open = "config-bash"
		return ActOpen
	case "addon":
		if i, err := strconv.Atoi(arg); err == nil && i < len(p.addons) {
			return a.runChoice(p.addons[i].Choices[0])
		}
	case "apply":
		if len(p.pending) > 0 {
			a.Changes, p.pending = maps.Clone(p.pending), nil
			return ActApply
		}
	case "cfgback":
		return a.back()
	}
	return ActNone
}

// cycle anda step valores na opção (1 avança, -1 volta); voltar ao gravado desfaz a escolha.
func (a *App) cycle(key string, step int) {
	opts := a.options(key)
	if len(opts) == 0 {
		return
	}
	current, _ := a.chosen(key)
	next := 0
	for i, o := range opts {
		if o.Value == current {
			next = (i + step + len(opts)) % len(opts)
		}
	}
	if opts[next].Value == a.setting(key) {
		delete(a.cfg.pending, key)
		return
	}
	if a.cfg.pending == nil {
		a.cfg.pending = map[string]string{}
	}
	a.cfg.pending[key] = opts[next].Value
}

func (a *App) updateConfig(k Key) Action {
	p := &a.cfg
	switch k.Kind {
	case KUp, KWheelUp:
		p.cursor = max(p.cursor-1, 0)
	case KDown, KTab, KWheelDown:
		p.cursor = min(p.cursor+1, len(a.configIDs())-1)
	case KEnter, KSpace:
		ids := a.configIDs()
		return a.configTap(ids[min(p.cursor, len(ids)-1)])
	}
	return ActNone
}
