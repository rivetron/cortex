package report

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rivetron/cortex/src/domain"
)

func TestGenerateReport(t *testing.T) {
	start := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	result := &domain.ScanResult{
		Domain:    "example.test",
		StartTime: start,
		EndTime:   start.Add(time.Minute),
		Subdomains: []*domain.Subdomain{
			{Name: "www.example.test", IPAddresses: []string{"192.0.2.1"}, CNAMEs: []string{"cdn.example.test"}, Source: "DNS, Brute Force", IsActive: true},
			{Name: "api.example.test", Source: "DNS", IsActive: true},
			{Name: "old.example.test", Source: "HackerTarget"},
			{Name: "gone.example.test", Source: "HackerTarget"},
		},
	}
	result.CalculateStats()

	generator, err := NewMarkdownGenerator(filepath.Join(t.TempDir(), "reports"))
	if err != nil {
		t.Fatalf("NewMarkdownGenerator failed: %v", err)
	}
	path, err := generator.GenerateReport(result)
	if err != nil {
		t.Fatalf("GenerateReport failed: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	content := string(data)
	for _, want := range []string{
		"# Subdomain Scan Report: example.test",
		"- **Total Subdomains Found:** 4",
		"| `www.example.test` | 192.0.2.1 | cdn.example.test | DNS, Brute Force |",
		"| `api.example.test` | N/A | N/A | DNS |",
		"| `old.example.test` | HackerTarget |",
		"| DNS | 2 | 50.0% |",
		"| Brute Force | 1 | 25.0% |",
		"## 🎯 Recommendations",
	} {
		if !strings.Contains(content, want) {
			t.Errorf("Report does not contain %q", want)
		}
	}
	if strings.Index(content, "`api.example.test`") > strings.Index(content, "`www.example.test`") {
		t.Error("Subdomains should be sorted by name")
	}
}

func TestGenerateReportWithoutSubdomains(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	generator, err := NewMarkdownGenerator("")
	if err != nil {
		t.Fatalf("NewMarkdownGenerator failed: %v", err)
	}
	if !strings.HasSuffix(generator.outputDir, filepath.Join("Downloads", "cortex-reports")) {
		t.Errorf("Unexpected default directory: %s", generator.outputDir)
	}
	if content := generator.buildMarkdownContent(&domain.ScanResult{Domain: "example.test"}); !strings.Contains(content, "No Subdomains Found") {
		t.Error("An empty scan should say that nothing was found")
	}
}

func TestGenerateReportWriteError(t *testing.T) {
	generator := &MarkdownGenerator{outputDir: filepath.Join(t.TempDir(), "missing")}
	if _, err := generator.GenerateReport(&domain.ScanResult{Domain: "example.test"}); err == nil {
		t.Error("Expected an error when the report cannot be written")
	}
}
