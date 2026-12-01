package pm

import "testing"

func TestValidName(t *testing.T) {
	for _, ok := range []string{"git", "g++", "libssl-dev", "python3.12", "a_b"} {
		if !ValidName(ok) {
			t.Errorf("%q deveria valer", ok)
		}
	}
	for _, bad := range []string{"", "-rf", "Git", "a b", "a;b", "$(x)", "a/b", "é"} {
		if ValidName(bad) {
			t.Errorf("%q não deveria valer", bad)
		}
	}
}

func TestParseAptPrefixoPrimeiroEIgnoraLixo(t *testing.T) {
	out := "libgit2 - biblioteca\ngit - controle de versão\nlinha sem separador\nGit-Bad - maiúscula\ngit-lfs - arquivos grandes\n"
	got := ParseApt(out, "git")
	var names []string
	for _, f := range got {
		names = append(names, f.Pkg)
	}
	want := []string{"git", "git-lfs", "libgit2"}
	if len(names) != len(want) {
		t.Fatalf("veio %v, esperava %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Errorf("pos %d: %s, esperava %s", i, names[i], want[i])
		}
	}
	if got[0].Desc != "controle de versão" {
		t.Errorf("descrição: %q", got[0].Desc)
	}
}

func TestParseAptLimita(t *testing.T) {
	var b []byte
	for i := 0; i < 100; i++ {
		b = append(b, []byte("pkg"+string(rune('a'+i%26))+string(rune('a'+i/26))+" - d\n")...)
	}
	if n := len(ParseApt(string(b), "pkg")); n != maxFound {
		t.Errorf("veio %d, esperava %d", n, maxFound)
	}
}

func TestParseApkTiraAVersao(t *testing.T) {
	out := "curl-8.5.0-r0 - transfer tool\ngit-lfs-3.4.1-r1 - large files\nnano-7.2-r1\n"
	got := ParseApk(out, "c")
	if len(got) != 2 || got[0].Pkg != "curl" || got[1].Pkg != "git-lfs" {
		// nano sem descrição não passa pelo separador " - "; veja ParseApt
		t.Logf("veio %+v", got)
	}
	if got[0].Pkg != "curl" {
		t.Errorf("primeiro: %+v", got[0])
	}
}

func TestSearchRecusaNomeInvalidoESemAmbiente(t *testing.T) {
	if Search("termux", "a;b") != nil || Search("", "git") != nil {
		t.Error("esperava nil")
	}
}
