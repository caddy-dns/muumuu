# caddy-dns/muumuu specification

English | [日本語](spec.ja.md)

A thin wrapper that registers the libdns provider for the Muumuu-Domain API v2 (`github.com/libdns/muumuu`) as a Caddy DNS provider module. The DNS operations themselves live in libdns/muumuu; this repository only receives and validates the configuration.

## Target versions

- Caddy v2.10.0 or later (`go.mod` requires `github.com/caddyserver/caddy/v2` v2.10.0, the first release on libdns 1.x; CI builds with v2.10.0 and v2.11.9), Go 1.26
- libdns v1.1.1, `github.com/libdns/muumuu` v0.1.0
- Module path: `github.com/caddy-dns/muumuu`, package name: `muumuu`

## Module

- ID: `dns.providers.muumuu`
- Type: `type Provider struct{ *muumuu.Provider }` (embeds the Provider of libdns/muumuu, the same shape as other Caddy DNS modules)
- `New` returns `&Provider{Provider: new(muumuu.Provider)}`
- Interfaces implemented (checked at compile time): `caddy.Module`, `caddy.Provisioner`, `caddyfile.Unmarshaler`, `certmagic.DNSProvider`, `libdns.RecordGetter`, `libdns.RecordSetter`, `libdns.RecordAppender`, `libdns.RecordDeleter`

## Configuration

JSON:

```json
{ "name": "muumuu", "api_token": "{env.MUUMUU_PAT}" }
```

Caddyfile (both forms are accepted):

```caddyfile
dns muumuu {env.MUUMUU_PAT}

dns muumuu {
  api_token {env.MUUMUU_PAT}
}
```

- Specifying the token both as an argument and in the block is an error (an empty-string argument `""` counts as specified).
- Writing `api_token` twice inside the block is an error.
- An unknown subdirective is an error.
- Two or more arguments are an error.
- `UnmarshalCaddyfile` only parses the syntax and does not expand placeholders.

## Provision

- Expand placeholders with `caddy.NewReplacer().ReplaceAll(raw, "")`, where `raw` is the configured value recorded on the first call. Later calls expand again from the configured value, not from the already expanded one.
- An empty expanded token is an error. The message says that api_token is empty and asks to check that the placeholders found in the configured value (for example `{env.MUUMUU_PAT}`) are set. No characters other than the placeholders are put in the message.
- It is also an error if even a single `{` or `}` remains after expansion (the message never includes the expanded token).
- Provision does not call any external API (so that `caddy validate` does not touch the network).
- Provision has no side effects, so that it may be called more than once.

## Tests

- Use `caddyfile.NewTestDispenser` to test the argument form, the block form, specifying both, an unknown subdirective, and too many arguments.
- Provision: placeholders are expanded from an environment variable, an empty token is an error, and an unexpanded placeholder is an error.
- `go vet ./...` and `go test -race ./...` pass, and the code is gofmt-formatted.

## Build check

Use xcaddy (for example in the `caddy:2.11.9-builder` image), embed this repository from a local path, and confirm that the module is registered (CI does the same):

```bash
xcaddy build v2.11.9 \
  --with github.com/caddy-dns/muumuu=/src
./caddy list-modules | grep dns.providers.muumuu
```

Also validate a minimal Caddyfile that uses `dns muumuu {env.MUUMUU_PAT}` with `caddy validate` (set MUUMUU_PAT to a dummy value).
