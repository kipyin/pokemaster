// Package config loads and saves user settings as JSON with standard-library only dependencies.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Version is the only supported config schema version.
const Version = 1

// Config holds persisted user settings.
type Config struct {
	Version   int    `json:"version"`
	TextSpeed string `json:"text_speed"`
	Frame     int    `json:"frame"`
	Language  string `json:"language"`
	Renderer  string `json:"renderer"`
}

// Default returns the settings used when no config file exists or fields are absent.
func Default() Config {
	return Config{
		Version:   Version,
		TextSpeed: "mid",
		Frame:     1,
		Language:  "",
		Renderer:  "half",
	}
}

// Path returns the user config path: os.UserConfigDir()/pokemaster/config.json.
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("cannot locate user config directory: %w", err)
	}
	return filepath.Join(dir, "pokemaster", "config.json"), nil
}

type rawConfig struct {
	Version   json.RawMessage `json:"version"`
	TextSpeed json.RawMessage `json:"text_speed"`
	Frame     json.RawMessage `json:"frame"`
	Language  json.RawMessage `json:"language"`
	Renderer  json.RawMessage `json:"renderer"`
}

// Load reads path. A missing file returns defaults with no error. Unknown keys
// are ignored. Malformed JSON, read failures, or invalid known fields fail.
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Default(), nil
		}
		return Config{}, fmt.Errorf("cannot read config file %s: %w", path, err)
	}
	var raw *rawConfig
	if err := json.Unmarshal(data, &raw); err != nil {
		return Config{}, fmt.Errorf("config file %s is not valid JSON: %w", path, err)
	}
	if raw == nil {
		return Config{}, fmt.Errorf("config file %s: expected an object, got null", path)
	}
	cfg := Default()
	for _, field := range []struct {
		name string
		data json.RawMessage
		dst  any
	}{
		{"version", raw.Version, &cfg.Version},
		{"text_speed", raw.TextSpeed, &cfg.TextSpeed},
		{"frame", raw.Frame, &cfg.Frame},
		{"language", raw.Language, &cfg.Language},
		{"renderer", raw.Renderer, &cfg.Renderer},
	} {
		if field.data == nil {
			continue
		}
		if string(field.data) == "null" {
			return Config{}, fmt.Errorf("config file %s: invalid %s value null", path, field.name)
		}
		if err := json.Unmarshal(field.data, field.dst); err != nil {
			return Config{}, fmt.Errorf("config file %s is not valid JSON: invalid %s value %s: %w", path, field.name, field.data, err)
		}
	}
	if err := validate(path, cfg, raw.Language != nil); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Save validates cfg and writes it atomically through a same-directory temp file and rename.
func Save(path string, cfg Config) error {
	if err := validate(path, cfg, true); err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("cannot write config file %s: %w", path, err)
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("cannot encode config file %s: %w", path, err)
	}
	data = append(data, '\n')
	tmp, err := os.CreateTemp(dir, ".config-*.tmp")
	if err != nil {
		return fmt.Errorf("cannot write config file %s: %w", path, err)
	}
	tmpName := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}
	if _, err := tmp.Write(data); err != nil {
		cleanup()
		return fmt.Errorf("cannot write config file %s: %w", path, err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("cannot write config file %s: %w", path, err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("cannot write config file %s: %w", path, err)
	}
	return nil
}

func validate(path string, cfg Config, languageSet bool) error {
	if cfg.Version != Version {
		return fmt.Errorf("config file %s: unsupported version %d", path, cfg.Version)
	}
	if !validTextSpeed(cfg.TextSpeed) {
		return fmt.Errorf("config file %s: invalid text_speed value %q", path, cfg.TextSpeed)
	}
	if !validFrame(cfg.Frame) {
		return fmt.Errorf("config file %s: invalid frame value %d", path, cfg.Frame)
	}
	if languageSet && !validLanguage(cfg.Language) {
		return fmt.Errorf("config file %s: invalid language value %q", path, cfg.Language)
	}
	if !validRenderer(cfg.Renderer) {
		return fmt.Errorf("config file %s: invalid renderer value %q", path, cfg.Renderer)
	}
	return nil
}

func validTextSpeed(value string) bool {
	switch value {
	case "slow", "mid", "fast":
		return true
	default:
		return false
	}
}

func validFrame(value int) bool {
	return value >= 1 && value <= 3
}

func validLanguage(value string) bool {
	return value == "zh" || value == "en"
}

func validRenderer(value string) bool {
	switch value {
	case "kitty", "half", "chars":
		return true
	default:
		return false
	}
}
