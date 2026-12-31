package config

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadMissingReturnsDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "config.json")
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load missing = %v", err)
	}
	want := Default()
	if cfg != want {
		t.Fatalf("Load missing = %+v, want %+v", cfg, want)
	}
	if want.Version != 1 || want.TextSpeed != "mid" || want.Frame != 1 || want.Language != "" || want.Renderer != "half" {
		t.Fatalf("unexpected defaults: %+v", want)
	}
}

func TestLoadValidIgnoresUnknownKeys(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	data := `{"version":1,"text_speed":"fast","frame":2,"language":"en","renderer":"chars","future_option":true,"unknown":null,"nested":{"x":1,"frame":null}}`
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load = %v", err)
	}
	want := Config{Version: 1, TextSpeed: "fast", Frame: 2, Language: "en", Renderer: "chars"}
	if cfg != want {
		t.Fatalf("Load = %+v, want %+v", cfg, want)
	}
}

func TestLoadPartialUsesDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"text_speed":"slow"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load = %v", err)
	}
	want := Config{Version: 1, TextSpeed: "slow", Frame: 1, Language: "", Renderer: "half"}
	if cfg != want {
		t.Fatalf("Load = %+v, want %+v", cfg, want)
	}
}

func TestLoadMalformedJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), path) || !strings.Contains(err.Error(), "not valid JSON") {
		t.Fatalf("Load malformed error = %v", err)
	}
}

func TestLoadUnreadable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), path) || !strings.Contains(err.Error(), "cannot read config file") {
		t.Fatalf("Load directory error = %v", err)
	}
}

func TestLoadInvalidFields(t *testing.T) {
	cases := []struct {
		name    string
		body    string
		field   string
		value   string
		message string
	}{
		{"version", `{"version":2}`, "version", "2", "unsupported version"},
		{"text_speed", `{"text_speed":"turbo"}`, "text_speed", "turbo", "invalid text_speed value"},
		{"frame-zero", `{"frame":0}`, "frame", "0", "invalid frame value"},
		{"frame-high", `{"frame":4}`, "frame", "4", "invalid frame value"},
		{"language", `{"language":"fr"}`, "language", "fr", "invalid language value"},
		{"language-empty", `{"language":""}`, "language", "", "invalid language value"},
		{"renderer", `{"renderer":"halfblock"}`, "renderer", "halfblock", "invalid renderer value"},
		{"version-null", `{"version":null}`, "version", "null", "invalid version value"},
		{"text_speed-null", `{"text_speed":null}`, "text_speed", "null", "invalid text_speed value"},
		{"frame-null", `{"frame": null }`, "frame", "null", "invalid frame value"},
		{"language-null", `{"language":null}`, "language", "null", "invalid language value"},
		{"renderer-null", `{"renderer":null}`, "renderer", "null", "invalid renderer value"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.json")
			if err := os.WriteFile(path, []byte(tc.body), 0o644); err != nil {
				t.Fatal(err)
			}
			_, err := Load(path)
			if err == nil {
				t.Fatal("Load accepted invalid config")
			}
			_, detail, found := strings.Cut(err.Error(), path)
			if !found {
				t.Fatalf("error %q missing path %q", err, path)
			}
			for _, want := range []string{tc.field, tc.value, tc.message} {
				if !strings.Contains(detail, want) {
					t.Fatalf("error %q missing %q", err, want)
				}
			}
		})
	}
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"frame":"1"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), path) || !strings.Contains(err.Error(), "not valid JSON") {
		t.Fatalf("type mismatch error = %v", err)
	}
}

func TestSaveCreatesDirectoryAndReloads(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "pokemaster", "config.json")
	cfg := Config{Version: 1, TextSpeed: "fast", Frame: 3, Language: "zh", Renderer: "kitty"}
	if err := Save(path, cfg); err != nil {
		t.Fatalf("Save = %v", err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load = %v", err)
	}
	if got != cfg {
		t.Fatalf("reloaded = %+v, want %+v", got, cfg)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "config.json" {
		t.Fatalf("leftover files after atomic save: %v", entries)
	}
	var raw map[string]any
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"version", "text_speed", "frame", "language", "renderer"} {
		if _, ok := raw[key]; !ok {
			t.Fatalf("saved JSON missing %q: %s", key, data)
		}
	}
	if len(raw) != 5 {
		t.Fatalf("saved JSON has unexpected keys: %s", data)
	}
}

func TestSaveReplacesExistingAtomically(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	old := Config{Version: 1, TextSpeed: "slow", Frame: 1, Language: "zh", Renderer: "half"}
	next := Config{Version: 1, TextSpeed: "mid", Frame: 2, Language: "en", Renderer: "chars"}
	if err := Save(path, old); err != nil {
		t.Fatal(err)
	}
	if err := Save(path, next); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil || got != next {
		t.Fatalf("reloaded = %+v, %v", got, err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "config.json" {
		t.Fatalf("leftover temp files: %v", entries)
	}
}

func TestSaveFailure(t *testing.T) {
	dir := t.TempDir()
	blocker := filepath.Join(dir, "not-a-dir")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := Default()
	cfg.Language = "en"
	path := filepath.Join(blocker, "config.json")
	if err := Save(path, cfg); err == nil || !strings.Contains(err.Error(), path) {
		t.Fatalf("Save under file error = %v", err)
	}
	if err := Save(filepath.Join(dir, "config.json"), Config{Version: 2}); err == nil {
		t.Fatal("Save accepted invalid version")
	}
}

func TestPathSuffix(t *testing.T) {
	path, err := Path()
	if err != nil {
		t.Skipf("no user config dir in this environment: %v", err)
	}
	if !strings.HasSuffix(filepath.ToSlash(path), "pokemaster/config.json") {
		t.Fatalf("Path = %q", path)
	}
}

func TestStdlibOnlyDependencies(t *testing.T) {
	cmd := exec.Command("go", "list", "-f", "{{join .Imports \",\"}}", "github.com/kipyin/pokemaster/internal/config")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go list failed: %v\n%s", err, out)
	}
	for _, imp := range strings.Split(strings.TrimSpace(string(out)), ",") {
		if imp == "" {
			continue
		}
		first, _, _ := strings.Cut(imp, "/")
		if strings.Contains(first, ".") {
			t.Errorf("config imports non-stdlib package %s", imp)
		}
	}
}

func TestLoadRejectsNull(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(" \nnull\t"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), path) || !strings.Contains(err.Error(), "null") {
		t.Fatalf("Load null error = %v", err)
	}
}
