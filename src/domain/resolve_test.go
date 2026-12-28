package domain

import (
	"slices"
	"testing"
	"time"

	"github.com/rivetron/cortex/src/internal/dnstest"
)

func TestResolve(t *testing.T) {
	dnstest.Start(t, dnstest.Zone{"www.example.test": {A: "192.0.2.1", CNAME: "cdn.example.test"}})

	sub := NewSubdomain("www.example.test", "Test")
	if err := sub.Resolve(); err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}
	if !sub.IsActive || !slices.Equal(sub.IPAddresses, []string{"192.0.2.1"}) || !slices.Equal(sub.CNAMEs, []string{"cdn.example.test"}) {
		t.Errorf("Unexpected result: %+v", sub)
	}

	missing := NewSubdomain("missing.example.test", "Test")
	missing.IsActive = true
	if err := missing.Resolve(); err == nil || missing.IsActive {
		t.Errorf("A missing name should fail and be inactive, got err=%v active=%v", err, missing.IsActive)
	}

	if err := NewSubdomain("", "Test").Resolve(); err == nil {
		t.Error("Expected an error for an empty name")
	}
}

func TestCalculateStats(t *testing.T) {
	start := time.Now()
	result := &ScanResult{
		StartTime:  start,
		EndTime:    start.Add(90 * time.Second),
		Subdomains: []*Subdomain{{Source: "DNS", IsActive: true}, {Source: "DNS"}, {Source: "HackerTarget"}},
	}
	result.CalculateStats()

	slices.Sort(result.Sources)
	if result.TotalFound != 3 || result.ActiveSubs != 1 || result.Duration != "1m30s" || !slices.Equal(result.Sources, []string{"DNS", "HackerTarget"}) {
		t.Errorf("Unexpected stats: %+v", result)
	}
}
