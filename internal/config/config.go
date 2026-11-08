package config

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Root      string          `yaml:"root"`
	REST      RESTConfig      `yaml:"rest"`
	Debug     bool            `yaml:"debug"`
	Inventory InventoryConfig `yaml:"inventory"`
	// Wallet	struct	{}		`yaml:"wallet"`
}

type RESTConfig struct {
	Addr string `yaml:"addr"`
}

type InventoryConfig struct {
	HotbarSlots int `yaml:"hotbar_slots"`
}

func Load(cfgPath string) (Config, error) {
	// 1. Defaults
	cfg := Config{
		Root:  ".",
		REST:  RESTConfig{Addr: "127.0.0.1:8080"},
		Debug: false,
		Inventory: InventoryConfig{
			HotbarSlots: 3,
		},
	}

	// 2. Read YAML
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return cfg, fmt.Errorf("[ERROR] Config - read config: %w", err)
	}

	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("[ERROR] Config - parse config: %w", err)
	}

	// 3. Environment overrides
	if v, ok := os.LookupEnv("AGENTBACKPACK_ROOT"); ok {
		cfg.Root = v
	}
	if v, ok := os.LookupEnv("AGENTBACKPACK_REST_ADDR"); ok {
		cfg.REST.Addr = v
	}

	if v, ok := os.LookupEnv("AGENTBACKPACK_DEBUG"); ok {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return cfg, fmt.Errorf("APP_DEBUG: %w", err)
		}
		cfg.Debug = b
	}

	if v, ok := os.LookupEnv("AGENTBACKPACK_HOTBAR_SLOTS"); ok {
		n, err := strconv.Atoi(v)
		if err != nil {
			return cfg, fmt.Errorf("AGENTBACKPACK_HOTBAR_SLOTS: %w", err)
		}
		cfg.Inventory.HotbarSlots = n
	}

	// 4. Validation
	if strings.TrimSpace(cfg.Root) == "" {
		return cfg, fmt.Errorf("root must not be empty")
	}
	_, port, err := net.SplitHostPort(cfg.REST.Addr)
	if err != nil {
		return cfg, fmt.Errorf("rest.addr must be host:port: %w", err)
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 0 || n > 65535 {
		return cfg, fmt.Errorf("rest.addr port must be between 0 and 65535")
	}

	if cfg.Inventory.HotbarSlots < 1 {
		return cfg, fmt.Errorf("hotbar_limit must be positive")
	}

	// 5. Resolve relative roots against the config directory.
	if !filepath.IsAbs(cfg.Root) {
		cfg.Root = filepath.Join(filepath.Dir(cfgPath), cfg.Root)
	}
	cfg.Root, err = filepath.Abs(cfg.Root)
	if err != nil {
		return cfg, err
	}

	return cfg, nil
}
