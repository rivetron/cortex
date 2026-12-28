// Package dnstest answers DNS lookups from an in-memory zone so that tests do not need the network
package dnstest

import (
	"context"
	"net"
	"net/netip"
	"strings"
	"testing"

	"golang.org/x/net/dns/dnsmessage"
)

// Records holds the answers for a single name
type Records struct {
	A     string
	CNAME string
	MX    string
	NS    string
	TXT   string
}

// Zone maps names, without a trailing dot, to their records
type Zone map[string]Records

// Start points the default resolver at the zone until the test ends. Unknown names do not exist.
func Start(t testing.TB, zone Zone) {
	t.Helper()

	conn, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to start DNS server: %v", err)
	}
	go serve(conn, zone)

	previous := net.DefaultResolver
	net.DefaultResolver = &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
			var dialer net.Dialer
			return dialer.DialContext(ctx, "udp", conn.LocalAddr().String())
		},
	}

	t.Cleanup(func() {
		net.DefaultResolver = previous
		_ = conn.Close()
	})
}

func serve(conn net.PacketConn, zone Zone) {
	buffer := make([]byte, 1500)
	for {
		n, client, err := conn.ReadFrom(buffer)
		if err != nil {
			return
		}

		var query dnsmessage.Message
		if err := query.Unpack(buffer[:n]); err != nil || len(query.Questions) == 0 {
			continue
		}

		reply := answer(query, zone)
		if packed, err := reply.Pack(); err == nil {
			_, _ = conn.WriteTo(packed, client)
		}
	}
}

func answer(query dnsmessage.Message, zone Zone) dnsmessage.Message {
	question := query.Questions[0]
	reply := dnsmessage.Message{
		Header:    dnsmessage.Header{ID: query.ID, Response: true, RecursionAvailable: true},
		Questions: query.Questions[:1],
	}

	records, ok := zone[strings.TrimSuffix(question.Name.String(), ".")]
	if !ok {
		reply.RCode = dnsmessage.RCodeNameError
		return reply
	}

	add := func(name dnsmessage.Name, body dnsmessage.ResourceBody) {
		header := dnsmessage.ResourceHeader{Name: name, Class: dnsmessage.ClassINET, TTL: 60}
		reply.Answers = append(reply.Answers, dnsmessage.Resource{Header: header, Body: body})
	}

	switch {
	case question.Type == dnsmessage.TypeA && records.A != "":
		owner := question.Name
		if records.CNAME != "" {
			owner = dnsmessage.MustNewName(records.CNAME + ".")
			add(question.Name, &dnsmessage.CNAMEResource{CNAME: owner})
		}
		add(owner, &dnsmessage.AResource{A: netip.MustParseAddr(records.A).As4()})
	case question.Type == dnsmessage.TypeMX && records.MX != "":
		add(question.Name, &dnsmessage.MXResource{Pref: 10, MX: dnsmessage.MustNewName(records.MX + ".")})
	case question.Type == dnsmessage.TypeNS && records.NS != "":
		add(question.Name, &dnsmessage.NSResource{NS: dnsmessage.MustNewName(records.NS + ".")})
	case question.Type == dnsmessage.TypeTXT && records.TXT != "":
		add(question.Name, &dnsmessage.TXTResource{TXT: []string{records.TXT}})
	}

	return reply
}
