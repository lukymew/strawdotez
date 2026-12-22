package ui

// Palette troca as cores das telas do straw. O terminal (Termux) não muda.
type Palette struct {
	ID, Name string
	colors   map[string]string // código ANSI padrão -> código do tema
}

func rgb(r, g, b string) string { return "38;2;" + r + ";" + g + ";" + b }

func palette(id, name, title, accent, group, ok, sel string) Palette {
	return Palette{id, name, map[string]string{
		"1;36": "1;" + title, "36": title,
		"33": accent, "1;33": "1;" + accent,
		"1;35": "1;" + group, "32": ok,
		"7": "38;2;0;0;0;48;2;" + sel,
	}}
}

// Palettes são os temas do menu; o primeiro usa as cores do próprio terminal.
var Palettes = []Palette{
	{ID: "default", Name: "Terminal"},
	palette("dracula", "Dracula", rgb("139", "233", "253"), rgb("241", "250", "140"), rgb("255", "121", "198"), rgb("80", "250", "123"), "189;147;249"),
	palette("gruvbox", "Gruvbox", rgb("131", "165", "152"), rgb("250", "189", "47"), rgb("211", "134", "155"), rgb("184", "187", "38"), "254;128;25"),
	palette("nord", "Nord", rgb("136", "192", "208"), rgb("235", "203", "139"), rgb("180", "142", "173"), rgb("163", "190", "140"), "129;161;193"),
	palette("matrix", "Matrix", rgb("0", "255", "65"), rgb("150", "255", "150"), rgb("0", "200", "60"), rgb("0", "255", "65"), "0;200;60"),
}

// PaletteByID devolve o tema (o padrão, se não existir).
func PaletteByID(id string) Palette {
	for _, p := range Palettes {
		if p.ID == id {
			return p
		}
	}
	return Palettes[0]
}

// next devolve o tema seguinte na lista.
func (p Palette) next() Palette {
	for i, q := range Palettes {
		if q.ID == p.ID {
			return Palettes[(i+1)%len(Palettes)]
		}
	}
	return Palettes[min(1, len(Palettes)-1)]
}
