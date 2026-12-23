package ui

import "strconv"

// A apresentação da primeira abertura: poucas telas, puláveis a qualquer momento.

const tourSteps = 3

func (a *App) openTour() { a.tourStep = 1 }

// nextTour avança; depois da última tela, fecha.
func (a *App) nextTour() {
	if a.tourStep++; a.tourStep > tourSteps {
		a.closeTour()
	}
}

func (a *App) closeTour() {
	a.tourStep = 0
	if a.TourDone != nil {
		_ = a.TourDone() // se não gravar, só aparece de novo
	}
}

func (a *App) updateTour(k Key) Action {
	switch k.Kind {
	case KCtrlC:
		return ActQuit
	case KEnter, KSpace, KRight:
		a.nextTour()
	case KLeft:
		a.tourStep = max(a.tourStep-1, 1)
	case KEsc:
		a.closeTour()
	case KRune:
		if k.R == 'q' {
			a.closeTour()
		}
	case KClick:
		for _, z := range a.zones {
			if k.Y == z.y && k.X >= z.x0 && k.X < z.x1 {
				switch z.id {
				case "tour:next":
					a.nextTour()
				case "tour:skip":
					a.closeTour()
				}
				break
			}
		}
	}
	return ActNone
}

// viewTour monta a tela da apresentação.
func (a *App) viewTour() []string {
	p := &page{}
	n := strconv.Itoa(a.tourStep)
	var body []string
	for _, l := range wrap(a.D.M("tour"+n), a.W-6) {
		body = append(body, a.Th.c("37", fill(l, a.W-6)))
	}
	p.add(block{lines: a.panel(a.D.M("tour"+n+"_title")+"  "+n+"/"+strconv.Itoa(tourSteps), body)})
	next := "tour_next"
	if a.tourStep == tourSteps {
		next = "tour_start"
	}
	a.buttons(p, button{"tour:next", a.D.M(next), "32"}, button{"tour:skip", a.D.M("tour_skip"), "37"})
	a.scroll = 0
	return a.window(p, 0)
}
