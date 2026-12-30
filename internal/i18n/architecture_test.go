package i18n

import (
	"os/exec"
	"strings"
	"testing"
)

func TestStdlibOnlyDependencies(t *testing.T) {
	cmd := exec.Command("go", "list", "-f", "{{.ImportPath}}|{{join .Imports \",\"}}",
		"github.com/kipyin/pokemaster/internal/game",
		"github.com/kipyin/pokemaster/internal/i18n",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go list failed: %v\n%s", err, out)
	}
	checked := 0
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		path, imports, ok := strings.Cut(line, "|")
		if !ok {
			t.Fatalf("unexpected go list line %q", line)
		}
		checked++
		for _, imp := range strings.Split(imports, ",") {
			if imp == "" {
				continue
			}
			first, _, _ := strings.Cut(imp, "/")
			internal := strings.HasPrefix(imp, "github.com/kipyin/pokemaster/")
			if !internal && strings.Contains(first, ".") {
				t.Errorf("%s imports non-stdlib package %s", path, imp)
			}
			for _, forbidden := range []string{"internal/render", "internal/ui", "bubbletea", "lipgloss", "charmbracelet/x/ansi"} {
				if strings.Contains(imp, forbidden) {
					t.Errorf("%s imports terminal dependency %s", path, imp)
				}
			}
		}
	}
	if checked != 2 {
		t.Fatalf("checked %d packages, want 2", checked)
	}
}
