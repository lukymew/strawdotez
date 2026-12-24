package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/lukymew/strawdotez/internal/app"
	"github.com/lukymew/strawdotez/internal/data"
	"github.com/lukymew/strawdotez/internal/pm"
	"github.com/lukymew/strawdotez/internal/proc"
)

const defaultRepo = "meus-dotfiles"

// myGitHub guia, no terminal, até os dotfiles ficarem num repositório privado da pessoa.
// A senha é digitada só no GitHub; o menu não vê nem guarda nada.
func myGitHub(d *data.Data, env string) error {
	in := bufio.NewReader(os.Stdin)
	ask := func(q string) string {
		fmt.Print("\n" + q + " ")
		s, _ := in.ReadString('\n')
		return strings.TrimSpace(s)
	}
	yes := func(q string) bool {
		a := strings.ToLower(ask(q + " " + d.M("hub_yes_no")))
		return a == "s" || a == "y"
	}
	fmt.Println("\n" + d.M("hub_intro"))

	if _, err := proc.LookPath("gh"); err != nil {
		if !yes(d.M("hub_need_gh")) {
			return nil
		}
		if err := pm.Install(env, []string{"gh"}); err != nil {
			return pause(d, err)
		}
	}
	out, err := proc.Command("chezmoi", "source-path").Output()
	if err != nil {
		return pause(d, err)
	}
	hub := &app.MyGitHub{Source: strings.TrimSpace(string(out))}
	user, err := hub.User()
	if err != nil {
		if !yes(d.M("hub_login")) {
			return nil
		}
		if err := run("gh", "auth", "login"); err != nil {
			return pause(d, err)
		}
		if user, err = hub.User(); err != nil {
			return pause(d, err)
		}
	}
	fmt.Println("\n" + d.M("hub_user", user))
	if hub.Mine(user) { // o dono do projeto: nada é criado, e o repositório pode ser público
		fmt.Println("\n" + d.M("hub_mine"))
	} else {
		name := ask(d.M("hub_name", defaultRepo))
		if name == "" {
			name = defaultRepo
		}
		if !yes(d.M("hub_confirm", user+"/"+name)) {
			return nil
		}
		switch err := hub.Create(user, name); {
		case errors.Is(err, app.ErrRepoName):
			fmt.Println("\n" + d.M("hub_bad_name"))
			return pause(d, nil)
		case errors.Is(err, app.ErrRepoExists):
			fmt.Println("\n" + d.M("hub_exists"))
			return pause(d, nil)
		case err != nil:
			return pause(d, err)
		}
	}
	if err := app.SetGitSend(homeDir(), true); err != nil {
		return pause(d, err)
	}
	fmt.Println("\n" + d.M("hub_done"))
	return pause(d, nil)
}
