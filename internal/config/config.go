package config

import (
    "fmt"
    "os"
    "strconv"

    "gopkg.in/yaml.v3"
)


type Config struct {
	Debug		bool			`yaml:"debug"`
	Inventory	InventoryConfig	`yaml:"inventory"`
	// Wallet	struct	{}		`yaml:"wallet"`
}

type InventoryConfig struct {
    HotbarSlots int `yaml:"hotbar_slots"`
}

func Load(cfgPath string) (Config, error) {
    // 1. Defaults
    cfg := Config{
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
    if cfg.Inventory.HotbarSlots < 1 {
        return cfg, fmt.Errorf("hotbar_limit must be positive")
    }

    return cfg, nil
}
