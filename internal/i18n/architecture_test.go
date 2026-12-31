package i18n

import (
	"os/exec"
	"slices"
	"strings"
	"testing"
)

func TestStdlibOnlyDependencies(t *testing.T) {
	const root = "github.com/kipyin/pokemaster/internal/"
	want := []string{root + "config", root + "game", root + "i18n"}
	cmd := exec.Command("go", "list", "-deps", "-f", "{{if not .Standard}}{{.ImportPath}}{{end}}", "../config", "../game", ".")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go list failed: %v\n%s", err, out)
	}
	got := strings.Fields(string(out))
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("non-standard packages in dependency graph: %v, want only %v", got, want)
	}
}
