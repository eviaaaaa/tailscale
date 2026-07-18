// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

package dns

import (
	"testing"

	"tailscale.com/types/dnstype"
	"tailscale.com/util/dnsname"
)

func TestHasUpstreamResolverForName(t *testing.T) {
	fqdn := func(s string) dnsname.FQDN {
		f, err := dnsname.ToFQDN(s)
		if err != nil {
			t.Fatalf("ToFQDN(%q): %v", s, err)
		}
		return f
	}
	res := []*dnstype.Resolver{{Addr: "1.1.1.1"}}

	tests := []struct {
		name string
		cfg  Config
		host string
		want bool
	}{
		{
			name: "default resolvers cover everything",
			cfg:  Config{DefaultResolvers: res},
			host: "ifconfig.me.",
			want: true,
		},
		{
			name: "split route covers matching host",
			cfg:  Config{Routes: map[dnsname.FQDN][]*dnstype.Resolver{fqdn("example.com."): res}},
			host: "foo.example.com.",
			want: true,
		},
		{
			name: "split route does not cover unrelated host",
			cfg:  Config{Routes: map[dnsname.FQDN][]*dnstype.Resolver{fqdn("example.com."): res}},
			host: "ifconfig.me.",
			want: false,
		},
		{
			name: "no resolvers at all",
			cfg:  Config{},
			host: "ifconfig.me.",
			want: false,
		},
		{
			name: "split route with no resolvers still covers (authoritative/local)",
			cfg:  Config{Routes: map[dnsname.FQDN][]*dnstype.Resolver{fqdn("example.com."): nil}},
			host: "foo.example.com.",
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.cfg.HasUpstreamResolverForName(fqdn(tt.host)); got != tt.want {
				t.Errorf("HasUpstreamResolverForName(%q) = %v, want %v", tt.host, got, tt.want)
			}
		})
	}
}
