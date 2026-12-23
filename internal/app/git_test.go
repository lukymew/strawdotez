package app

import (
	"errors"
	"strings"
	"testing"
)

func TestCommitRecusaSegredoNovo(t *testing.T) {
	var ran []string
	status := "?? private_dot_ssh/id_ed25519\n"
	r := &Repo{GitRun: func(args ...string) (string, error) {
		ran = append(ran, strings.Join(args, " "))
		if args[0] == "status" {
			return status, nil
		}
		return "", nil
	}}
	if _, err := r.Git("commit"); !errors.Is(err, ErrSecret) || len(ran) != 1 {
		t.Fatalf("não pode salvar: %v %v", err, ran)
	}
	status, ran = " M internal/ui/keys.go\n", nil
	if _, err := r.Git("commit"); err != nil || len(ran) != 3 {
		t.Fatalf("mudança em arquivo já versionado é salva: %v %v", err, ran)
	}
}
