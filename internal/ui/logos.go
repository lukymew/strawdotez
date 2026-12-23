package ui

import "strings"

// O logo do terminal: tocar no botão abre a lista, com a prévia do escolhido.

// logoSource é o que a prévia precisa (feito por app.Config).
type logoSource interface {
	LogoText(name string) string
	OwnLogo(name string) bool
}

// logoPreviewRows é a altura máxima da prévia.
const logoPreviewRows = 12

// logoCells são o botão do logo e, aberto, um por logo, mais criar e editar.
func (a *App) logoCells(icon string) []cfgCell {
	head := a.optionCell("logo", icon)
	head.id = "logolist"
	if !a.cfg.logos {
		head.text += " ▸"
		return []cfgCell{head}
	}
	head.text += " ▾"
	out := []cfgCell{head}
	current, _ := a.chosen("logo")
	for _, o := range a.options("logo") {
		mark, color := "○ ", "37"
		if o.Value == current {
			mark, color = "● ", "32"
		}
		out = append(out, cfgCell{"logo:" + o.Value, mark + o.Name, color})
	}
	if l, ok := a.Config.(logoSource); ok && l.OwnLogo(current) {
		out = append(out, cfgCell{"logoedit", "📝 " + a.D.M("cfg_b_logoedit"), "37"})
	}
	return append(out, cfgCell{"logonew", "➕ " + a.D.M("cfg_b_logonew"), "36"})
}

// logoPreview desenha o logo escolhido dentro da caixa do grupo.
func (a *App) logoPreview(w int) []string {
	l, ok := a.Config.(logoSource)
	if !ok {
		return nil
	}
	current, _ := a.chosen("logo")
	text := strings.TrimRight(l.LogoText(current), "\n")
	if text == "" {
		return nil
	}
	edge := a.Th.c("90", "│")
	var out []string
	for i, s := range strings.Split(text, "\n") {
		if i == logoPreviewRows {
			out = append(out, " "+edge+" "+a.Th.c("2", fill("…", w-4))+" "+edge)
			break
		}
		out = append(out, " "+edge+" "+a.Th.c("34", fill(printable(s), w-4))+" "+edge)
	}
	return out
}

// pickLogo escolhe o logo; vale depois do Aplicar.
func (a *App) pickLogo(name string) {
	if name == a.setting("logo") {
		delete(a.cfg.pending, "logo")
		return
	}
	if a.cfg.pending == nil {
		a.cfg.pending = map[string]string{}
	}
	a.cfg.pending["logo"] = name
}
