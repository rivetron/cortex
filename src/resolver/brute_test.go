package resolver

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/rivetron/cortex/src/internal/dnstest"
)

func TestBruteResolverCustomWordlist(t *testing.T) {
	dnstest.Start(t, dnstest.Zone{
		"alpha.example.test":   {A: "192.0.2.1"},
		"skipped.example.test": {A: "192.0.2.2"},
	})

	wordlist := filepath.Join(t.TempDir(), "words.txt")
	if err := os.WriteFile(wordlist, []byte("# comment\n alpha \n\nbeta\n"), 0600); err != nil {
		t.Fatal(err)
	}

	resolver, err := NewBruteResolver(wordlist, NewDNSResolver(nil, time.Second), time.Second)
	if err != nil {
		t.Fatalf("NewBruteResolver failed: %v", err)
	}
	if want := []string{"alpha", "beta"}; !slices.Equal(resolver.wordlist, want) {
		t.Errorf("Expected wordlist %v, got %v", want, resolver.wordlist)
	}

	subdomains, err := resolver.DiscoverSubdomains(context.Background(), "example.test", 0)
	if err != nil {
		t.Fatalf("DiscoverSubdomains failed: %v", err)
	}
	if got := names(subdomains); !slices.Equal(got, []string{"alpha.example.test"}) {
		t.Errorf("Unexpected subdomains: %v", got)
	}
}

func TestBruteResolverWordlistErrors(t *testing.T) {
	dir := t.TempDir()

	for name, path := range map[string]string{
		"missing file": filepath.Join(dir, "missing.txt"),
		"directory":    dir,
	} {
		if _, err := NewBruteResolver(path, nil, time.Second); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestBruteResolverDefaultWordlist(t *testing.T) {
	resolver, err := NewBruteResolver("", nil, time.Second)
	if err != nil {
		t.Fatalf("NewBruteResolver failed: %v", err)
	}
	if !slices.Contains(resolver.wordlist, "www") {
		t.Error("Default wordlist should contain www")
	}
}
