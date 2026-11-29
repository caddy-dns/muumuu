# caddy-dns/muumuu 仕様

[English](spec.md) | 日本語

ムームードメイン API v2 の libdns プロバイダー（`github.com/libdns/muumuu`）を、Caddy の DNS プロバイダーモジュールとして登録する薄いラッパー。DNS の操作の中身は libdns/muumuu 側にあり、このリポは設定の受け取りと検証だけを受け持つ。

## 対象バージョン

- Caddy v2.10.0 以降（`go.mod` は `github.com/caddyserver/caddy/v2` の v2.10.0 を要求する。libdns 1.x を使う最初の版。CI は v2.10.0 と v2.11.9 でビルドする）、Go 1.26
- libdns v1.1.1、`github.com/libdns/muumuu` v0.1.0
- モジュールパス: `github.com/caddy-dns/muumuu`、パッケージ名: `muumuu`

## モジュール

- ID: `dns.providers.muumuu`
- 型: `type Provider struct{ *muumuu.Provider }`（libdns/muumuu の Provider を埋め込む。Caddy の他の DNS モジュールと同じ形）
- `New` は `&Provider{Provider: new(muumuu.Provider)}` を返す
- 実装するインターフェース（コンパイル時に検査する）: `caddy.Module`、`caddy.Provisioner`、`caddyfile.Unmarshaler`、`certmagic.DNSProvider`、`libdns.RecordGetter`、`libdns.RecordSetter`、`libdns.RecordAppender`、`libdns.RecordDeleter`

## 設定

JSON:

```json
{ "name": "muumuu", "api_token": "{env.MUUMUU_PAT}" }
```

Caddyfile（どちらの書き方も受け付ける）:

```caddyfile
dns muumuu {env.MUUMUU_PAT}

dns muumuu {
  api_token {env.MUUMUU_PAT}
}
```

- 引数とブロックの両方でトークンを指定したらエラー（空文字列の引数 `""` も指定したものとして扱う）
- ブロック内で `api_token` を 2 回書いたらエラー
- 知らないサブディレクティブはエラー
- 引数が 2 つ以上ならエラー
- `UnmarshalCaddyfile` は構文の解析だけを行い、プレースホルダーを展開しない

## Provision

- 設定のままの値（初回の呼び出しで控える）から `caddy.NewReplacer().ReplaceAll(raw, "")` でプレースホルダーを展開する。2 回目以降の呼び出しも、展開済みの値ではなく設定のままの値から展開し直す
- 展開後のトークンが空ならエラー。エラー文は、api_token が空であることと、設定の値に含まれるプレースホルダー（例: `{env.MUUMUU_PAT}`）が設定されているか確かめることを伝える。プレースホルダー以外の文字は、エラー文に入れない
- 展開後に `{` か `}` が 1 つでも残っていればエラー（エラー文に、展開後のトークンの値は入れない）
- Provision では外部 API を呼ばない（`caddy validate` でネットワークに触れないため）
- Provision は複数回呼ばれてもよいように、副作用を持たない

## 試験

- `caddyfile.NewTestDispenser` で、引数の形・ブロックの形・両方指定・不明なサブディレクティブ・引数過多を試す
- Provision: 環境変数を設定して展開されること、空のときエラー、未展開のときエラー
- `go vet ./...`・`go test -race ./...` が通り、gofmt 済みであること

## ビルドの確認

xcaddy（例: `caddy:2.11.9-builder` のイメージ）を使い、このリポジトリをローカルのパスから組み込んで、モジュールが登録されることを確かめる（CI も同じことをする）:

```bash
xcaddy build v2.11.9 \
  --with github.com/caddy-dns/muumuu=/src
./caddy list-modules | grep dns.providers.muumuu
```

あわせて、`dns muumuu {env.MUUMUU_PAT}` を使う最小の Caddyfile を `caddy validate` で検証する（MUUMUU_PAT にはダミーの値を入れる）。
