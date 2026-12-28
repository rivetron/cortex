package utils

import (
	"testing"

	"github.com/fatih/color"
	"github.com/rivetron/cortex/src/domain"
)

func ExamplePrintResults() {
	color.NoColor = true

	PrintResults(&domain.ScanResult{Duration: "1s", TotalFound: 1, Sources: []string{"DNS"}})
	// Output:
	// ✅ Scan completed in 1s
	// 📊 Results:
	//    Total subdomains found: 1
	//    Active subdomains: 0
	//    Sources used: [DNS]
}

func TestPrintResultsWithActiveSubdomains(t *testing.T) {
	PrintResults(&domain.ScanResult{
		TotalFound: 2,
		ActiveSubs: 2,
		Subdomains: []*domain.Subdomain{
			{Name: "www.example.test", IPAddresses: []string{"192.0.2.1"}, Source: "DNS", IsActive: true},
			{Name: "api.example.test", Source: "HackerTarget", IsActive: true},
		},
	})
}
