package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// Footer mode identifiers persisted in config.json.
const (
	FooterHints  = "hints"
	FooterTmux   = "tmux"
	FooterHidden = "hidden"
)

// Config holds persisted user preferences for Phantom.
type Config struct {
	Theme            string `json:"theme"`
	Live             bool   `json:"live"`
	Footer           string `json:"footer"`
	ShiftMinutes     int    `json:"shift_minutes"`
	AutopilotSeconds int    `json:"autopilot_seconds"`
	Pace             string `json:"pace"`
}

// Default returns Phantom's baseline configuration.
func Default() Config {
	return Config{
		Theme:            "obsidian",
		Live:             false,
		Footer:           FooterHints,
		ShiftMinutes:     10,
		AutopilotSeconds: 45,
		Pace:             "normal",
	}
}

// Normalize clamps and canonicalizes loaded config fields.
func (c *Config) Normalize() {
	c.Theme = strings.ToLower(strings.TrimSpace(c.Theme))
	if c.Theme == "" {
		c.Theme = "obsidian"
	}
	switch strings.ToLower(strings.TrimSpace(c.Footer)) {
	case FooterHints, FooterTmux, FooterHidden:
		c.Footer = strings.ToLower(strings.TrimSpace(c.Footer))
	default:
		c.Footer = FooterHints
	}
	if c.ShiftMinutes < 1 || c.ShiftMinutes > 240 {
		c.ShiftMinutes = 10
	}
	if c.AutopilotSeconds < 5 || c.AutopilotSeconds > 3600 {
		c.AutopilotSeconds = 45
	}
	switch strings.ToLower(strings.TrimSpace(c.Pace)) {
	case "calm", "normal", "crunch":
		c.Pace = strings.ToLower(strings.TrimSpace(c.Pace))
	default:
		c.Pace = "normal"
	}
}

// LocalPath returns config.json in Phantom's own directory (or current directory when running via `go run`).
func LocalPath() string {
	exe, err := os.Executable()
	if err == nil && exe != "" {
		dir := filepath.Dir(exe)
		tmp := os.TempDir()
		if !strings.HasPrefix(dir, tmp) && !strings.Contains(dir, "go-build") {
			return filepath.Join(dir, "config.json")
		}
	}
	if wd, err := os.Getwd(); err == nil && wd != "" {
		return filepath.Join(wd, "config.json")
	}
	return "config.json"
}

// XDGPath returns ~/.config/phantom/config.json (respecting XDG_CONFIG_HOME).
func XDGPath() string {
	if xdg := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); xdg != "" {
		return filepath.Join(xdg, "phantom", "config.json")
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".config", "phantom", "config.json")
}

// LoadFrom reads a JSON config file into defaults, returning defaults when the file is absent.
func LoadFrom(path string) (Config, error) {
	cfg := Default()
	if strings.TrimSpace(path) == "" {
		return cfg, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return cfg, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Default(), err
	}
	cfg.Normalize()
	return cfg, nil
}

// Load resolves the active config file (explicit path -> Phantom dir config.json -> ~/.config/phantom/config.json).
// It returns the loaded config and the save target path.
func Load(explicitPath string) (Config, string, error) {
	if strings.TrimSpace(explicitPath) != "" {
		cfg, err := LoadFrom(explicitPath)
		return cfg, explicitPath, err
	}
	local := LocalPath()
	if _, err := os.Stat(local); err == nil {
		cfg, loadErr := LoadFrom(local)
		return cfg, local, loadErr
	}
	xdg := XDGPath()
	if xdg != "" {
		if _, err := os.Stat(xdg); err == nil {
			cfg, loadErr := LoadFrom(xdg)
			// Persist future auto-saves into Phantom's own directory as requested
			return cfg, local, loadErr
		}
	}
	return Default(), local, nil
}

// Save writes cfg as formatted JSON to path atomically.
func Save(path string, cfg Config) error {
	if strings.TrimSpace(path) == "" {
		return nil
	}
	cfg.Normalize()
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return os.WriteFile(path, raw, 0o600)
	}
	return nil
}
