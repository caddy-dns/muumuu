package muumuu

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
)

func parse(input string) (*Provider, error) {
	p := &Provider{}
	err := p.UnmarshalCaddyfile(caddyfile.NewTestDispenser(input))
	return p, err
}

func TestCaddyModule(t *testing.T) {
	info := Provider{}.CaddyModule()
	if info.ID != "dns.providers.muumuu" {
		t.Fatalf("ID = %q", info.ID)
	}
	m, ok := info.New().(*Provider)
	if !ok || m.Provider == nil {
		t.Fatal("New should return a value with the embedded Provider initialized")
	}
}

func TestUnmarshalCaddyfile(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr string
	}{
		{"argument form", `muumuu {env.MUUMUU_PAT}`, "{env.MUUMUU_PAT}", ""},
		{"block form", "muumuu {\n api_token {env.MUUMUU_PAT}\n}", "{env.MUUMUU_PAT}", ""},
		{"both argument and block", "muumuu tok1 {\n api_token tok2\n}", "", "duplicate"},
		{"unknown subdirective", "muumuu {\n foo bar\n}", "", "unknown subdirective"},
		{"too many arguments", `muumuu tok1 tok2`, "", "wrong argument count"},
		{"too many arguments in block", "muumuu {\n api_token a b\n}", "", "wrong argument count"},
		{"no argument in block", "muumuu {\n api_token\n}", "", "wrong argument count"},
		{"empty argument and block", "muumuu \"\" {\n api_token x\n}", "", "duplicate"},
		{"duplicate in block", "muumuu {\n api_token a\n api_token b\n}", "", "duplicate"},
		{"no token", `muumuu`, "", "not specified"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := parse(tt.input)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want contains %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if p.APIToken != tt.want {
				t.Fatalf("APIToken = %q, want %q", p.APIToken, tt.want)
			}
		})
	}
}

func TestUnmarshalDoesNotExpand(t *testing.T) {
	t.Setenv("MUUMUU_PAT", "secret")
	p, err := parse(`muumuu {env.MUUMUU_PAT}`)
	if err != nil {
		t.Fatal(err)
	}
	if p.APIToken != "{env.MUUMUU_PAT}" {
		t.Fatalf("UnmarshalCaddyfile expanded the placeholder: %q", p.APIToken)
	}
}

func TestProvision(t *testing.T) {
	tests := []struct {
		name    string
		env     string
		token   string
		want    string
		wantErr string
	}{
		{"expanded", "secret", "{env.MUUMUU_PAT}", "secret", ""},
		{"literal value", "", "literal", "literal", ""},
		{"empty environment variable", "", "{env.MUUMUU_PAT}", "", "{env.MUUMUU_PAT}"},
		{"empty token", "x", "", "", "empty"},
		{"unexpanded form remains", "{unexpanded}", "{env.MUUMUU_PAT}", "", "unexpanded"},
		{"missing closing brace", "x", "{env.MUUMUU_PAT", "", "unexpanded"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("MUUMUU_PAT", tt.env)
			p := (Provider{}).CaddyModule().New().(*Provider)
			p.APIToken = tt.token
			err := p.Provision(caddy.Context{})
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want contains %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if p.APIToken != tt.want {
				t.Fatalf("APIToken = %q, want %q", p.APIToken, tt.want)
			}
			// Repeated calls yield the same result.
			if err := p.Provision(caddy.Context{}); err != nil || p.APIToken != tt.want {
				t.Fatalf("second Provision: err = %v, APIToken = %q", err, p.APIToken)
			}
		})
	}
}

func TestJSON(t *testing.T) {
	p := (Provider{}).CaddyModule().New().(*Provider)
	if err := json.Unmarshal([]byte(`{"api_token":"{env.MUUMUU_PAT}"}`), p); err != nil {
		t.Fatal(err)
	}
	if p.APIToken != "{env.MUUMUU_PAT}" {
		t.Fatalf("APIToken = %q", p.APIToken)
	}
}

func TestProvisionErrorHidesToken(t *testing.T) {
	t.Setenv("MUUMUU_PAT", "{muu_pat_secret}")
	p := (Provider{}).CaddyModule().New().(*Provider)
	p.APIToken = "{env.MUUMUU_PAT}"
	err := p.Provision(caddy.Context{})
	if err == nil || strings.Contains(err.Error(), "muu_pat_secret") {
		t.Fatalf("error message contains the token value: %v", err)
	}
}

func TestProvisionEmptyWithoutPlaceholderHidesValue(t *testing.T) {
	p := (Provider{}).CaddyModule().New().(*Provider)
	err := p.Provision(caddy.Context{})
	if err == nil || strings.Contains(err.Error(), "{") {
		t.Fatalf("err = %v", err)
	}
}

// Verifies that each call expands from the configured value instead of
// re-expanding an already expanded one.
func TestProvisionExpandsFromRawEachTime(t *testing.T) {
	p := (Provider{}).CaddyModule().New().(*Provider)
	p.APIToken = "{env.MUUMUU_PAT}"
	t.Setenv("MUUMUU_PAT", "first")
	if err := p.Provision(caddy.Context{}); err != nil || p.APIToken != "first" {
		t.Fatalf("first call: err = %v, APIToken = %q", err, p.APIToken)
	}
	t.Setenv("MUUMUU_PAT", "second")
	if err := p.Provision(caddy.Context{}); err != nil || p.APIToken != "second" {
		t.Fatalf("second call: err = %v, APIToken = %q", err, p.APIToken)
	}
}

// Verifies that only placeholders are quoted, even when the configured value
// also contains other characters.
func TestPlaceholdersOfDropsOtherCharacters(t *testing.T) {
	got := placeholdersOf("literal-secret{env.A}mid-secret{env.B}tail {broken")
	if got != "{env.A}, {env.B}" {
		t.Fatalf("placeholdersOf = %q", got)
	}
	if placeholdersOf("literal-secret") != "" {
		t.Fatal("a value without placeholders must yield an empty string")
	}
}

// Verifies that the empty-token error quotes the placeholder and nothing else.
func TestProvisionEmptyQuotesPlaceholder(t *testing.T) {
	t.Setenv("MUUMUU_PAT", "")
	p := (Provider{}).CaddyModule().New().(*Provider)
	p.APIToken = "{env.MUUMUU_PAT}"
	err := p.Provision(caddy.Context{})
	want := "muumuu: api_token is empty; check that {env.MUUMUU_PAT} is set"
	if err == nil || err.Error() != want {
		t.Fatalf("err = %v, want %q", err, want)
	}
}
