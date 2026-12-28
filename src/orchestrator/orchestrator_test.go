package orchestrator

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/rivetron/cortex/src/config"
	"github.com/rivetron/cortex/src/domain"
	"github.com/rivetron/cortex/src/internal/dnstest"
)

func TestDiscoverSubdomains(t *testing.T) {
	// The HTTP sources are unreachable because their names do not exist in this zone
	dnstest.Start(t, dnstest.Zone{
		"www.example.test":    {A: "192.0.2.1"},
		"custom.example.test": {A: "192.0.2.2"},
	})

	wordlist := filepath.Join(t.TempDir(), "words.txt")
	if err := os.WriteFile(wordlist, []byte("www\ncustom\n"), 0600); err != nil {
		t.Fatal(err)
	}

	cfg := config.GetDefaultResolverConfig()
	cfg.WordlistPath = wordlist
	cfg.Timeout, cfg.HTTPTimeout = time.Second, time.Second

	orchestrator, err := NewOrchestrator(cfg)
	if err != nil {
		t.Fatalf("NewOrchestrator failed: %v", err)
	}

	result, err := orchestrator.DiscoverSubdomains(context.Background(), "example.test")
	if err != nil {
		t.Fatalf("DiscoverSubdomains failed: %v", err)
	}

	if result.TotalFound != 2 || result.ActiveSubs != 2 {
		t.Errorf("Expected 2 active subdomains, got %d of %d", result.ActiveSubs, result.TotalFound)
	}

	found := make(map[string]*domain.Subdomain)
	for _, sub := range result.Subdomains {
		found[sub.Name] = sub
	}
	if sub := found["www.example.test"]; sub == nil || sub.Source != "DNS, Brute Force" {
		t.Errorf("www should be found by both methods, got %+v", sub)
	}
	if found["custom.example.test"] == nil {
		t.Error("custom should be found by brute force")
	}
}

func TestNewOrchestratorMissingWordlist(t *testing.T) {
	cfg := config.GetDefaultResolverConfig()
	cfg.WordlistPath = filepath.Join(t.TempDir(), "missing.txt")

	if _, err := NewOrchestrator(cfg); err == nil {
		t.Error("Expected an error for a missing wordlist")
	}
}

func TestGetDomainInfo(t *testing.T) {
	dnstest.Start(t, dnstest.Zone{
		"example.test": {MX: "mx.example.test", NS: "ns.example.test", TXT: "hello"},
	})

	orchestrator, err := NewOrchestrator(&config.ResolverConfig{Timeout: time.Second, HTTPTimeout: time.Second})
	if err != nil {
		t.Fatalf("NewOrchestrator failed: %v", err)
	}

	info, err := orchestrator.GetDomainInfo("example.test")
	if err != nil {
		t.Fatalf("GetDomainInfo failed: %v", err)
	}
	for _, key := range []string{"mx_records", "ns_records", "txt_records"} {
		if _, ok := info[key]; !ok {
			t.Errorf("Expected %s in %v", key, info)
		}
	}
	if _, ok := info["certificate"]; ok {
		t.Error("A host without an address should have no certificate")
	}
}
