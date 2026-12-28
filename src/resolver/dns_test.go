package resolver

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/rivetron/cortex/src/domain"
	"github.com/rivetron/cortex/src/internal/dnstest"
)

// names returns the sorted names of the subdomains
func names(subdomains []*domain.Subdomain) []string {
	result := make([]string, 0, len(subdomains))
	for _, sub := range subdomains {
		result = append(result, sub.Name)
	}
	slices.Sort(result)
	return result
}

func TestNewDNSResolver(t *testing.T) {
	resolver := NewDNSResolver(nil, 5*time.Second)

	if len(resolver.servers) == 0 {
		t.Error("DNS resolver should have default servers when none provided")
	}

	if resolver.timeout != 5*time.Second {
		t.Error("DNS resolver timeout not set correctly")
	}

	customServers := []string{"1.1.1.1:53", "9.9.9.9:53"}
	resolver2 := NewDNSResolver(customServers, 3*time.Second)

	if len(resolver2.servers) != 2 {
		t.Error("DNS resolver should use custom servers when provided")
	}

	if resolver2.servers[0] != customServers[0] {
		t.Error("DNS resolver should preserve custom server order")
	}
}

func TestDNSResolverDiscoverSubdomains(t *testing.T) {
	dnstest.Start(t, dnstest.Zone{
		"www.example.test":     {A: "192.0.2.1"},
		"mail.example.test":    {A: "192.0.2.2"},
		"unusual.example.test": {A: "192.0.2.3"},
	})

	subdomains, err := NewDNSResolver(nil, time.Second).DiscoverSubdomains(context.Background(), "example.test")
	if err != nil {
		t.Fatalf("DiscoverSubdomains failed: %v", err)
	}

	if got, want := names(subdomains), []string{"mail.example.test", "www.example.test"}; !slices.Equal(got, want) {
		t.Errorf("Expected %v, got %v", want, got)
	}

	for _, sub := range subdomains {
		if sub.Source != "DNS" {
			t.Errorf("Expected source to be 'DNS', got '%s'", sub.Source)
		}
	}
}

func TestResolveSubdomainsStopsWhenCancelled(t *testing.T) {
	dnstest.Start(t, dnstest.Zone{"www.example.test": {A: "192.0.2.1"}})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	subdomains, err := NewDNSResolver(nil, time.Second).ResolveSubdomains(ctx, "example.test", []string{"www"}, 0)
	if err != nil {
		t.Fatalf("ResolveSubdomains failed: %v", err)
	}
	if len(subdomains) != 0 {
		t.Errorf("Expected no lookups after cancellation, got %v", names(subdomains))
	}
}

func TestDNSRecords(t *testing.T) {
	dnstest.Start(t, dnstest.Zone{
		"example.test": {MX: "mx.example.test", NS: "ns.example.test", TXT: "v=spf1 -all"},
	})

	resolver := NewDNSResolver(nil, time.Second)
	lookups := map[string]struct {
		lookup func(string) ([]string, error)
		want   string
	}{
		"MX":  {resolver.GetMXRecords, "mx.example.test"},
		"NS":  {resolver.GetNSRecords, "ns.example.test"},
		"TXT": {resolver.GetTXTRecords, "v=spf1 -all"},
	}

	for name, tt := range lookups {
		t.Run(name, func(t *testing.T) {
			records, err := tt.lookup("example.test")
			if err != nil {
				t.Fatalf("lookup failed: %v", err)
			}
			if !slices.Equal(records, []string{tt.want}) {
				t.Errorf("Expected [%s], got %v", tt.want, records)
			}

			if _, err := tt.lookup("missing.test"); err == nil {
				t.Error("Expected an error for a missing domain")
			}
		})
	}
}
