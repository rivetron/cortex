package cmd

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rivetron/cortex/src/internal/dnstest"
)

// execute runs cortex with the given arguments and returns what it printed
func execute(t *testing.T, args ...string) (string, error) {
	t.Helper()

	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = writer
	defer func() { os.Stdout = stdout }()

	output := make(chan string)
	go func() {
		data, _ := io.ReadAll(reader)
		output <- string(data)
	}()

	rootCmd.SetArgs(args)
	rootCmd.SetErr(io.Discard)
	err = rootCmd.Execute()
	_ = writer.Close()

	return <-output, err
}

func TestScan(t *testing.T) {
	dnstest.Start(t, dnstest.Zone{"www.example.test": {A: "192.0.2.1"}})
	dir := t.TempDir()

	output, err := execute(t, "--no-color", "--crt=false", "--passive=false", "--brute=false", "-o", dir, "example.test")
	if err != nil {
		t.Fatalf("scan failed: %v", err)
	}
	for _, want := range []string{"example.test", "www.example.test", "192.0.2.1", "Report saved"} {
		if !strings.Contains(output, want) {
			t.Errorf("Output does not contain %q", want)
		}
	}

	reports, err := filepath.Glob(filepath.Join(dir, "subdomains-report-example.test-*.md"))
	if err != nil || len(reports) != 1 {
		t.Errorf("Expected one report, got %v (%v)", reports, err)
	}
}

func TestScanErrors(t *testing.T) {
	dnstest.Start(t, dnstest.Zone{})
	dir := t.TempDir()
	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := execute(t); err == nil {
		t.Error("Expected an error without a domain")
	}
	if _, err := execute(t, "--brute", "-w", filepath.Join(dir, "missing.txt"), "example.test"); err == nil {
		t.Error("Expected an error for a missing wordlist")
	}
	if _, err := execute(t, "--brute=false", "--crt=false", "--passive=false", "-o", filepath.Join(file, "reports"), "example.test"); err == nil {
		t.Error("Expected an error for an unusable output directory")
	}
}

func TestVersion(t *testing.T) {
	output, err := execute(t, "version")
	if err != nil {
		t.Fatalf("version failed: %v", err)
	}
	if !strings.Contains(output, "github.com/rivetron/cortex") {
		t.Errorf("Unexpected output: %s", output)
	}
}
