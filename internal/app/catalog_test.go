package app

import (
	"strings"
	"testing"

	"github.com/lukymew/strawdotez/internal/data"
)

func TestCatalogo(t *testing.T) {
	b, put, _ := setup(t)
	put(".local/share/strawdotez/addons.tsv", "utils\tUtilidades\tx\nnet\tRede\ty\n")
	put(".config/strawdotez/addons/meu.sh.off", "")
	put(".config/strawdotez/profiles/casa.txt", "jq\n")
	put("Scripts/oi.sh", "# desc.pt: diz oi\n")
	put(".local/share/strawdotez/scripts/oi.sh", "# desc.pt: do projeto\n")
	put(".local/share/strawdotez/scripts/ports.sh", "# desc.pt: portas\n")
	d := &data.Data{Lang: "pt",
		Modules:  []data.Module{{ID: "a", Packages: map[string][]string{"termux": {"jq", "tree"}}}, {ID: "b", Packages: map[string][]string{"termux": {"jq"}}}},
		Profiles: []data.Profile{{ID: "dev", Modules: []string{"a", "b"}}, {ID: "pc", Modules: []string{"a"}, Only: []string{"apt"}}}}
	c := &Catalog{Home: b.Home, Env: "termux", Data: func() *data.Data { return d }, Off: func() []string { return []string{"net"} }}
	names := func(tab string) string {
		var s []string
		for _, i := range c.Items(tab) {
			s = append(s, i.Group+":"+i.Title)
		}
		return strings.Join(s, " ")
	}
	if got := names("store"); got != "new: project:utils project:net mine:meu" {
		t.Fatal(got)
	}
	st := c.Items("store")
	if st[1].Choices[0].Key != "do_off" || st[2].Choices[0].Key != "do_on" || *st[3].On {
		t.Fatalf("%+v", st)
	}
	if got := names("profiles"); got != "new: project:dev mine:casa" {
		t.Fatal(got)
	}
	if p := c.Items("profiles")[1].Choices[0].Pkgs; strings.Join(p, " ") != "jq tree" {
		t.Fatal(p)
	}
	if got := names("scripts"); got != "new: mine:oi.sh project:ports.sh" {
		t.Fatal(got)
	}
	if c.Items("scripts")[1].Desc != "diz oi" {
		t.Fatal("descrição")
	}
}
