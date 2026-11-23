// Package config loads config.yaml and applies environment overrides.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

const minTokenLen = 16

type Config struct {
	// Root is the base directory; the database lives at <root>/data/data.db.
	Root      string          `yaml:"root"`
	Debug     bool            `yaml:"debug"`
	REST      RESTConfig      `yaml:"rest"`
	Auth      AuthConfig      `yaml:"auth"`
	Inventory InventoryConfig `yaml:"inventory"`
}

type RESTConfig struct {
	Addr string `yaml:"addr"`
}

type AuthConfig struct {
	// Token is the bearer token for HTTP access. Prefer TokenFile or the
	// AGENTBACKPACK_AUTH_TOKEN environment variable over writing it here.
	Token     string `yaml:"token"`
	TokenFile string `yaml:"token_file"`
	// Disabled turns HTTP authentication off. Only for trusted local use.
	Disabled bool `yaml:"disabled"`
}

type InventoryConfig struct {
	HotbarSlots int `yaml:"hotbar_slots"`
}

// DBPath is the SQLite database file.
func (c Config) DBPath() string {
	return filepath.Join(c.Root, "data", "data.db")
}

// CheckHTTPAuth reports an error unless HTTP mode has a token or auth is
// explicitly disabled.
func (c Config) CheckHTTPAuth() error {
	if c.Auth.Disabled || c.Auth.Token != "" {
		return nil
	}
	return errors.New("config: HTTP mode needs a token: set auth.token_file, auth.token or AGENTBACKPACK_AUTH_TOKEN (or auth.disabled: true for trusted local use)")
}

func defaults() Config {
	return Config{
		Root:      ".",
		REST:      RESTConfig{Addr: "127.0.0.1:8080"},
		Inventory: InventoryConfig{HotbarSlots: 3},
	}
}

// Load reads cfgPath, applies AGENTBACKPACK_* environment overrides and
// validates the result. Relative paths are resolved against the config
// file's directory.
func Load(cfgPath string) (Config, error) {
	cfg := defaults()

	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return cfg, fmt.Errorf("config: read %s: %w", cfgPath, err)
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true) // catch typos in keys
	if err := dec.Decode(&cfg); err != nil && !errors.Is(err, io.EOF) {
		return cfg, fmt.Errorf("config: parse %s: %w", cfgPath, err)
	}

	if err := applyEnv(&cfg); err != nil {
		return cfg, err
	}

	baseDir := filepath.Dir(cfgPath)
	if cfg.Root, err = resolve(baseDir, cfg.Root); err != nil {
		return cfg, err
	}
	if err := loadToken(&cfg.Auth, baseDir); err != nil {
		return cfg, err
	}
	if err := validate(cfg); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func applyEnv(cfg *Config) error {
	if v, ok := os.LookupEnv("AGENTBACKPACK_ROOT"); ok {
		cfg.Root = v
	}
	if v, ok := os.LookupEnv("AGENTBACKPACK_REST_ADDR"); ok {
		cfg.REST.Addr = v
	}
	if v, ok := os.LookupEnv("AGENTBACKPACK_AUTH_TOKEN"); ok {
		cfg.Auth.Token = v
	}
	if v, ok := os.LookupEnv("AGENTBACKPACK_AUTH_TOKEN_FILE"); ok {
		cfg.Auth.TokenFile = v
	}
	boolEnvs := map[string]*bool{
		"AGENTBACKPACK_DEBUG":         &cfg.Debug,
		"AGENTBACKPACK_AUTH_DISABLED": &cfg.Auth.Disabled,
	}
	for name, dst := range boolEnvs {
		if v, ok := os.LookupEnv(name); ok {
			b, err := strconv.ParseBool(v)
			if err != nil {
				return fmt.Errorf("config: %s: %w", name, err)
			}
			*dst = b
		}
	}
	if v, ok := os.LookupEnv("AGENTBACKPACK_HOTBAR_SLOTS"); ok {
		n, err := strconv.Atoi(v)
		if err != nil {
			return fmt.Errorf("config: AGENTBACKPACK_HOTBAR_SLOTS: %w", err)
		}
		cfg.Inventory.HotbarSlots = n
	}
	return nil
}

func loadToken(a *AuthConfig, baseDir string) error {
	a.Token = strings.TrimSpace(a.Token)
	if a.TokenFile == "" {
		return nil
	}
	if a.Token != "" {
		return errors.New("config: set only one of auth.token and auth.token_file")
	}
	path, err := resolve(baseDir, a.TokenFile)
	if err != nil {
		return err
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("config: read auth.token_file: %w", err)
	}
	a.TokenFile = path
	a.Token = strings.TrimSpace(string(b))
	if a.Token == "" {
		return fmt.Errorf("config: auth.token_file %s is empty", path)
	}
	return nil
}

func validate(cfg Config) error {
	if strings.TrimSpace(cfg.Root) == "" {
		return errors.New("config: root must not be empty")
	}
	_, port, err := net.SplitHostPort(cfg.REST.Addr)
	if err != nil {
		return fmt.Errorf("config: rest.addr must be host:port: %w", err)
	}
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		return fmt.Errorf("config: rest.addr port must be between 1 and 65535, got %q", port)
	}
	if cfg.Inventory.HotbarSlots < 1 {
		return fmt.Errorf("config: inventory.hotbar_slots must be at least 1, got %d", cfg.Inventory.HotbarSlots)
	}
	if cfg.Auth.Token != "" && len(cfg.Auth.Token) < minTokenLen {
		return fmt.Errorf("config: auth token must be at least %d characters", minTokenLen)
	}
	return nil
}

func resolve(baseDir, p string) (string, error) {
	if !filepath.IsAbs(p) {
		p = filepath.Join(baseDir, p)
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", fmt.Errorf("config: resolve %q: %w", p, err)
	}
	return abs, nil
}
