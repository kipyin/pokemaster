package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kipyin/pokemaster/internal/config"
	"github.com/kipyin/pokemaster/internal/i18n"
	"github.com/kipyin/pokemaster/internal/ui"
)

func TestRunFailsFastOnInvalidConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	path, err := config.Path()
	if err != nil {
		t.Skipf("no user config dir: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		body  string
		args  []string
		field string
		value string
	}{
		{`{"frame":9}`, nil, "frame", "9"},
		{`{"language":null}`, []string{"--lang", "en"}, "language", "null"},
		{`{"renderer":null}`, []string{"--renderer", "chars"}, "renderer", "null"},
		{`null`, nil, "object", "null"},
	} {
		t.Run(tc.field, func(t *testing.T) {
			if err := os.WriteFile(path, []byte(tc.body), 0o644); err != nil {
				t.Fatal(err)
			}
			var stderr bytes.Buffer
			if code := run(tc.args, &stderr); code != 2 {
				t.Fatalf("invalid config exited %d, want 2: %s", code, &stderr)
			}
			for _, want := range []string{path, tc.field, tc.value} {
				if !strings.Contains(stderr.String(), want) {
					t.Fatalf("stderr %q missing %q", stderr.String(), want)
				}
			}
		})
	}
}

func TestRunFailsFastOnMalformedConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	path, err := config.Path()
	if err != nil {
		t.Skipf("no user config dir: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{oops"), 0o644); err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	if code := run(nil, &stderr); code == 0 {
		t.Fatal("malformed config exited zero")
	}
	if !strings.Contains(stderr.String(), path) || !strings.Contains(stderr.String(), "not valid JSON") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestResolveSessionUsesConfigAndCLIOverrides(t *testing.T) {
	cfg := config.Config{Version: 1, TextSpeed: "fast", Frame: 3, Language: "zh", Renderer: "chars"}
	t.Setenv("LANG", "en_US.UTF-8")
	session, err := resolveSession(cfg, false, "auto", false, "auto")
	if err != nil {
		t.Fatal(err)
	}
	if session.mode != "chars" || session.locale != i18n.ZH || session.langOverride || session.rendererOverride {
		t.Fatalf("config session = %+v", session)
	}
	if session.baseConfig.Language != "zh" || session.baseConfig.Renderer != "chars" {
		t.Fatalf("base config = %+v", session.baseConfig)
	}

	session, err = resolveSession(cfg, true, "en", true, "halfblock")
	if err != nil {
		t.Fatal(err)
	}
	if session.mode != "halfblock" || session.locale != i18n.EN || !session.langOverride || !session.rendererOverride {
		t.Fatalf("override session = %+v", session)
	}
	if session.baseConfig.Language != "zh" || session.baseConfig.Renderer != "chars" {
		t.Fatalf("CLI override mutated base config: %+v", session.baseConfig)
	}

	detected := config.Default()
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "zh_CN.UTF-8")
	session, err = resolveSession(detected, false, "auto", false, "auto")
	if err != nil {
		t.Fatal(err)
	}
	if session.locale != i18n.ZH || session.baseConfig.Language != "zh" || session.mode != "halfblock" {
		t.Fatalf("default session = %+v", session)
	}

	if _, err := resolveSession(cfg, true, "de", false, "auto"); err == nil {
		t.Fatal("invalid --lang accepted")
	}
	if _, err := resolveSession(cfg, false, "auto", true, "bogus"); err == nil {
		t.Fatal("invalid --renderer accepted")
	}
}

func TestRendererAndSpeedMapping(t *testing.T) {
	for _, tc := range []struct{ cfg, mode string }{{"kitty", "kitty"}, {"half", "halfblock"}, {"chars", "chars"}} {
		if got := rendererModeFromConfig(tc.cfg); got != tc.mode {
			t.Errorf("rendererModeFromConfig(%q) = %q, want %q", tc.cfg, got, tc.mode)
		}
	}
	if textSpeedFromConfig("slow") != ui.TextSpeedSlow || textSpeedFromConfig("fast") != ui.TextSpeedFast || textSpeedFromConfig("mid") != ui.TextSpeedMid {
		t.Fatal("text speed mapping wrong")
	}
}
