package ui

// Palette troca as cores das telas do straw. O terminal (Termux) não muda.
type Palette struct {
	ID, Name string
	colors   map[string]string // código ANSI padrão -> código do tema
	base     string            // fundo e texto da tela inteira ("" = os do terminal)
	screen   string            // cor do fundo para o terminal todo ("#rrggbb"; "" = a dele)
	bar      string            // fundo da barra de baixo ("" = cinza bem escuro)
}

func rgb(r, g, b string) string { return "38;2;" + r + ";" + g + ";" + b }

func palette(id, name, title, accent, group, ok, sel string) Palette {
	return Palette{ID: id, Name: name, colors: map[string]string{
		"1;36": "1;" + title, "36": title,
		"33": accent, "1;33": "1;" + accent,
		"1;35": "1;" + group, "32": ok, "35": group, "7;35": "1;7;" + group,
		"7": "38;2;0;0;0;48;2;" + sel,
	}}
}

// prototype usa as mesmas cores de docs/prototipo/interface.html.
func prototype() Palette {
	accent := rgb("92", "200", "255")
	return Palette{ID: "straw", Name: "Protótipo",
		bar: "48;2;20;28;37", screen: "#0e141b",
		base: rgb("215", "224", "234") + ";48;2;14;20;27",
		colors: map[string]string{
			"36": accent, "1;36": "1;" + accent, "1;33": "1;" + accent,
			"37": rgb("215", "224", "234"), "2": rgb("123", "138", "154"),
			"90": rgb("42", "54", "68"), "1;35": "1;" + rgb("157", "123", "255"),
			"35": rgb("157", "123", "255"), "7;35": "1;" + rgb("14", "20", "27") + ";48;2;157;123;255",
			"32": rgb("95", "208", "138"), "33": rgb("230", "192", "123"), "31": rgb("255", "107", "107"),
			"7": "1;" + accent + ";48;2;27;42;58",
		}}
}

// Palettes são os temas do menu; o primeiro é o padrão.
var Palettes = []Palette{
	prototype(),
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
