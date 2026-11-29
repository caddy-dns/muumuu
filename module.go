// Package muumuu is the Caddy DNS provider module (dns.providers.muumuu) for
// Muumuu Domain (ムームードメイン). It lets Caddy solve ACME DNS-01 challenges
// by managing DNS records through the Muumuu Domain API v2.
//
// The actual DNS operations live in github.com/libdns/muumuu. This package
// only receives and validates the configuration.
package muumuu

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	"github.com/caddyserver/certmagic"
	"github.com/libdns/libdns"
	muumuu "github.com/libdns/muumuu"
)

// Provider is the Caddy DNS provider module for Muumuu Domain (ムームードメイン),
// used to solve ACME DNS-01 challenges by managing DNS records through the
// Muumuu Domain API v2.
//
// It embeds the libdns/muumuu provider and needs a personal access token (PAT)
// with the permissions domains:read, dns:read and dns:write.
type Provider struct {
	*muumuu.Provider

	// rawAPIToken is the token exactly as configured, before placeholder
	// expansion. Provision records it on the first call and always expands
	// from it on later calls.
	rawAPIToken string
}

// placeholderPattern matches a single {...} placeholder.
var placeholderPattern = regexp.MustCompile(`\{[^{}]*\}`)

// placeholdersOf returns only the {...} placeholders found in raw, joined by
// ", ". All other characters of raw are dropped.
func placeholdersOf(raw string) string {
	return strings.Join(placeholderPattern.FindAllString(raw, -1), ", ")
}

func init() {
	caddy.RegisterModule(Provider{})
}

// CaddyModule returns the module ID and its constructor.
func (Provider) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{
		ID:  "dns.providers.muumuu",
		New: func() caddy.Module { return &Provider{Provider: new(muumuu.Provider)} },
	}
}

// Provision expands the placeholders in api_token and validates the result.
// Expansion always starts from the configured value, so repeated calls yield
// the same result. It does not call any external API, and error messages never
// include the expanded token value.
func (p *Provider) Provision(_ caddy.Context) error {
	if p.Provider == nil {
		p.Provider = new(muumuu.Provider)
	}
	if p.rawAPIToken == "" {
		p.rawAPIToken = p.APIToken
	}
	token := caddy.NewReplacer().ReplaceAll(p.rawAPIToken, "")
	if token == "" {
		// An empty result normally means the token was written only as
		// placeholders. Quote only the placeholders (never any other
		// characters of the configured value) so that a literal token can
		// not leak into the message.
		if found := placeholdersOf(p.rawAPIToken); found != "" {
			return fmt.Errorf("muumuu: api_token is empty; check that %s is set", found)
		}
		return errors.New("muumuu: api_token is empty")
	}
	if strings.ContainsAny(token, "{}") {
		return errors.New("muumuu: api_token still contains an unexpanded placeholder")
	}
	p.APIToken = token
	return nil
}

// UnmarshalCaddyfile parses the dns directive of a Caddyfile. It only parses
// the syntax and does not expand placeholders.
//
//	dns muumuu [<api_token>] {
//	    api_token <api_token>
//	}
func (p *Provider) UnmarshalCaddyfile(d *caddyfile.Dispenser) error {
	if p.Provider == nil {
		p.Provider = new(muumuu.Provider)
	}
	d.Next() // Skip the provider name.
	// Track usage with a boolean rather than the value, so that an empty
	// string argument ("") also counts as specified.
	argUsed := false
	if d.NextArg() {
		argUsed = true
		p.APIToken = d.Val()
	}
	if d.NextArg() {
		return d.ArgErr()
	}
	blockUsed := false
	for nesting := d.Nesting(); d.NextBlock(nesting); {
		switch d.Val() {
		case "api_token":
			if argUsed || blockUsed {
				return d.Err("duplicate api_token")
			}
			if !d.NextArg() {
				return d.ArgErr()
			}
			blockUsed = true
			p.APIToken = d.Val()
			if d.NextArg() {
				return d.ArgErr()
			}
		default:
			return d.Errf("unknown subdirective '%s'", d.Val())
		}
	}
	if !argUsed && !blockUsed {
		return d.Err("api_token is not specified")
	}
	return nil
}

// Verify at compile time that Provider implements the required interfaces.
var (
	_ caddy.Module          = (*Provider)(nil)
	_ caddy.Provisioner     = (*Provider)(nil)
	_ caddyfile.Unmarshaler = (*Provider)(nil)
	_ certmagic.DNSProvider = (*Provider)(nil)
	_ libdns.RecordGetter   = (*Provider)(nil)
	_ libdns.RecordSetter   = (*Provider)(nil)
	_ libdns.RecordAppender = (*Provider)(nil)
	_ libdns.RecordDeleter  = (*Provider)(nil)
)
