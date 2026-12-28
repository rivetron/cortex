package resolver

import (
	"context"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/rivetron/cortex/src/internal/dnstest"
)

type response struct {
	status int
	body   string
}

// fakeAPI replies per host instead of calling the real services
type fakeAPI map[string]response

func (f fakeAPI) RoundTrip(req *http.Request) (*http.Response, error) {
	res, ok := f[req.URL.Host]
	if !ok {
		return nil, errors.New("unexpected request to " + req.URL.Host)
	}
	if !strings.Contains(req.URL.RawQuery, "example.test") {
		return nil, errors.New("request does not contain the target domain")
	}
	return &http.Response{StatusCode: res.status, Body: io.NopCloser(strings.NewReader(res.body)), Request: req}, nil
}

func TestCertificateDiscoverSubdomains(t *testing.T) {
	tests := []struct {
		name string
		api  fakeAPI
		want []string
	}{
		{
			name: "filters wildcards, duplicates and other domains",
			api: fakeAPI{"crt.sh": {200, `[
				{"name_value":"WWW.example.test\n*.example.test\nexample.test"},
				{"name_value":"www.example.test\nother.test\nnotexample.test\n"}
			]`}},
			want: []string{"example.test", "www.example.test"},
		},
		{name: "server error", api: fakeAPI{"crt.sh": {502, ""}}},
		{name: "invalid JSON", api: fakeAPI{"crt.sh": {200, "<html>"}}},
		{name: "unreachable", api: fakeAPI{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resolver := NewCertificateResolver(time.Second)
			resolver.client.Transport = tt.api

			subdomains, err := resolver.DiscoverSubdomains(context.Background(), "example.test")
			if err != nil {
				t.Fatalf("DiscoverSubdomains failed: %v", err)
			}
			if got := names(subdomains); !slices.Equal(got, tt.want) {
				t.Errorf("Expected %v, got %v", tt.want, got)
			}
		})
	}
}

func TestGetCertificateInfoUnknownHost(t *testing.T) {
	dnstest.Start(t, dnstest.Zone{})

	if _, err := NewCertificateResolver(time.Second).GetCertificateInfo("example.test"); err == nil {
		t.Error("Expected an error for an unknown host")
	}
}

func TestPassiveDiscoverSubdomains(t *testing.T) {
	const hackerTarget, threatCrowd = "api.hackertarget.com", "www.threatcrowd.org"

	tests := []struct {
		name string
		api  fakeAPI
		want []string
	}{
		{
			name: "merges both sources",
			api: fakeAPI{
				hackerTarget: {200, "API.example.test,192.0.2.1\nerror check your query\n\nother.test,192.0.2.2\n"},
				threatCrowd:  {200, `{"response_code":"1","subdomains":["api.example.test","Dev.example.test",""]}`},
			},
			want: []string{"api.example.test", "dev.example.test"},
		},
		{
			name: "one source fails",
			api: fakeAPI{
				hackerTarget: {200, "api.example.test,192.0.2.1"},
				threatCrowd:  {500, ""},
			},
			want: []string{"api.example.test"},
		},
		{
			name: "no results",
			api: fakeAPI{
				hackerTarget: {429, ""},
				threatCrowd:  {200, `{"response_code":"0"}`},
			},
		},
		{name: "invalid JSON", api: fakeAPI{threatCrowd: {200, "<html>"}}},
		{name: "unreachable", api: fakeAPI{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resolver := NewPassiveResolver(time.Second)
			resolver.client.Transport = tt.api

			subdomains, err := resolver.DiscoverSubdomains(context.Background(), "example.test")
			if err != nil {
				t.Fatalf("DiscoverSubdomains failed: %v", err)
			}
			if got := names(subdomains); !slices.Equal(got, tt.want) {
				t.Errorf("Expected %v, got %v", tt.want, got)
			}
		})
	}
}
