package bridge

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

const maxRecentWirelessTargets = 10

type Config struct {
	SavedPIN              string   `json:"saved_pin,omitempty"`
	LastWirelessTarget    string   `json:"last_wireless_target,omitempty"`
	RecentWirelessTargets []string `json:"recent_wireless_targets,omitempty"`
}

// CachedWirelessTargets returns known wireless targets ordered most recent first.
func (c Config) CachedWirelessTargets() []string {
	var targets []string
	seen := make(map[string]bool)
	add := func(t string) {
		t = strings.TrimSpace(t)
		if t == "" || seen[t] {
			return
		}
		seen[t] = true
		targets = append(targets, t)
	}
	for _, t := range c.RecentWirelessTargets {
		add(t)
	}
	add(c.LastWirelessTarget)
	return targets
}

func SaveLastWirelessTarget(target string) error {
	target = strings.TrimSpace(target)
	if target == "" {
		return nil
	}
	cfg := LoadConfig()
	updated := make([]string, 0, len(cfg.RecentWirelessTargets)+1)
	updated = append(updated, target)
	for _, existing := range cfg.CachedWirelessTargets() {
		if existing == target {
			continue
		}
		updated = append(updated, existing)
		if len(updated) >= maxRecentWirelessTargets {
			break
		}
	}
	if cfg.LastWirelessTarget == target && len(updated) == len(cfg.RecentWirelessTargets) {
		same := true
		for i := range updated {
			if updated[i] != cfg.RecentWirelessTargets[i] {
				same = false
				break
			}
		}
		if same {
			return nil
		}
	}
	cfg.LastWirelessTarget = target
	cfg.RecentWirelessTargets = updated
	return SaveConfig(cfg)
}

func getConfigPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "termdroid", "config.json")
}

func LoadConfig() Config {
	path := getConfigPath()
	if path == "" {
		return Config{}
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}
	}
	return cfg
}

func SaveConfig(cfg Config) error {
	path := getConfigPath()
	if path == "" {
		return os.ErrNotExist
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0600)
}
