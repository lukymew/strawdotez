package pm

import "testing"

func TestParseInstalled(t *testing.T) {
	out := "jq\tinstall ok installed\ntree\tdeinstall ok config-files\nbash\tinstall ok installed\n"
	got := parseInstalled("termux", out, []string{"jq", "tree", "nmap"})
	if len(got) != 1 || !got["jq"] {
		t.Fatalf("dpkg: %v", got)
	}
	got = parseInstalled("apk", "jq\ntree\n", []string{"tree", "nmap"})
	if len(got) != 1 || !got["tree"] {
		t.Fatalf("apk: %v", got)
	}
}
