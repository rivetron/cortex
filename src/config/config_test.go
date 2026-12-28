package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/spf13/viper"
)

func load(t *testing.T, content string) (*Config, error) {
	t.Helper()
	viper.Reset()
	t.Cleanup(viper.Reset)

	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Chdir(dir)
	if content != "" {
		if err := os.WriteFile(filepath.Join(dir, "cortex.yaml"), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}

	return LoadConfig()
}

func TestLoadConfigDefaults(t *testing.T) {
	cfg, err := load(t, "")
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if cfg.Resolver.Timeout != 5*time.Second || cfg.Resolver.Threads != 100 {
		t.Errorf("Unexpected resolver defaults: %+v", cfg.Resolver)
	}
	if cfg.Output.Format != "markdown" || cfg.Logging.Level != "info" {
		t.Errorf("Unexpected defaults: %+v", cfg)
	}
}

func TestLoadConfigFromFile(t *testing.T) {
	cfg, err := load(t, "resolver:\n  threads: 7\n  timeout: 2s\noutput:\n  directory: reports\n")
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if cfg.Resolver.Threads != 7 || cfg.Resolver.Timeout != 2*time.Second || cfg.Output.Directory != "reports" {
		t.Errorf("File values were not used: %+v %+v", cfg.Resolver, cfg.Output)
	}
}

func TestLoadConfigErrors(t *testing.T) {
	for name, content := range map[string]string{
		"invalid YAML": "resolver: [",
		"wrong type":   "resolver:\n  threads: many\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := load(t, content); err == nil {
				t.Error("Expected an error")
			}
		})
	}
}

func TestGetDefaultResolverConfig(t *testing.T) {
	cfg := GetDefaultResolverConfig()
	if cfg.Threads != 100 || len(cfg.DNSServers) != 3 || !cfg.EnableDNS || !cfg.EnableCRT || !cfg.EnableBrute || !cfg.EnablePassive {
		t.Errorf("Unexpected defaults: %+v", cfg)
	}
}
