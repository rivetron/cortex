package dnstest

import (
	"errors"
	"net"
	"testing"
)

func TestStart(t *testing.T) {
	Start(t, Zone{
		"example.test":     {A: "192.0.2.1", MX: "mx.example.test", NS: "ns.example.test", TXT: "hello"},
		"www.example.test": {A: "192.0.2.2", CNAME: "cdn.example.test"},
	})

	if ips, err := net.LookupIP("example.test"); err != nil || len(ips) != 1 || ips[0].String() != "192.0.2.1" {
		t.Errorf("LookupIP() = %v, %v", ips, err)
	}
	if cname, err := net.LookupCNAME("www.example.test"); err != nil || cname != "cdn.example.test." {
		t.Errorf("LookupCNAME() = %q, %v", cname, err)
	}
	if mx, err := net.LookupMX("example.test"); err != nil || len(mx) != 1 || mx[0].Host != "mx.example.test." {
		t.Errorf("LookupMX() = %v, %v", mx, err)
	}
	if ns, err := net.LookupNS("example.test"); err != nil || len(ns) != 1 || ns[0].Host != "ns.example.test." {
		t.Errorf("LookupNS() = %v, %v", ns, err)
	}
	if txt, err := net.LookupTXT("example.test"); err != nil || len(txt) != 1 || txt[0] != "hello" {
		t.Errorf("LookupTXT() = %v, %v", txt, err)
	}

	var dnsErr *net.DNSError
	if _, err := net.LookupIP("missing.example.test"); !errors.As(err, &dnsErr) || !dnsErr.IsNotFound {
		t.Errorf("LookupIP() of an unknown name returned %v, want not found", err)
	}
}
