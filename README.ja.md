# caddy-dns/muumuu

[English](README.md) | 日本語

[ムームードメイン](https://muumuu-domain.com/)（API v2）向けの [Caddy](https://caddyserver.com/) の
DNS プロバイダーモジュールです。[libdns/muumuu](https://github.com/libdns/muumuu)
を包む薄いラッパーで、ムームードメインで管理しているドメインについて、Caddy が
ACME の DNS-01 チャレンジを解けるようにします。

モジュール ID: `dns.providers.muumuu`

## ビルド

[xcaddy](https://github.com/caddyserver/xcaddy) で行います。

```bash
xcaddy build --with github.com/caddy-dns/muumuu
./caddy list-modules | grep dns.providers.muumuu
```

Docker で行う場合（ローカルに Go は不要です）。公式の Caddy イメージの `builder` イメージを使います。

```dockerfile
FROM caddy:2.11.9-builder AS builder
RUN xcaddy build v2.11.9 --with github.com/caddy-dns/muumuu

FROM caddy:2.11.9
COPY --from=builder /usr/bin/caddy /usr/bin/caddy
```

## 設定

ムームードメインで、次の権限を持つ個人用アクセストークン（PAT）を作ります:
`domains:read`、`dns:read`、`dns:write`。トークンに有効期限を設定した場合は、
切れる前に差し替えてください。

### Caddyfile

```caddyfile
example.com {
  tls {
    dns muumuu {env.MUUMUU_PAT}
  }
}
```

ブロックの書き方も使えます。

```caddyfile
example.com {
  tls {
    dns muumuu {
      api_token {env.MUUMUU_PAT}
    }
  }
}
```

トークンを引数とブロックの両方で指定した場合、知らないサブディレクティブを書いた場合、
引数を 2 つ以上渡した場合は、いずれもエラーになります。

### JSON

モジュール単体の設定:

```json
{ "name": "muumuu", "api_token": "{env.MUUMUU_PAT}" }
```

Caddy の JSON 設定の全体の中では、ACME の発行元の DNS チャレンジの `provider` に入れます。

```json
{
  "apps": {
    "tls": {
      "automation": {
        "policies": [
          {
            "subjects": ["example.com"],
            "issuers": [
              {
                "module": "acme",
                "challenges": {
                  "dns": {
                    "provider": { "name": "muumuu", "api_token": "{env.MUUMUU_PAT}" }
                  }
                }
              }
            ]
          }
        ]
      }
    }
  }
}
```

プレースホルダーは、モジュールの Provision 時に展開されます。展開後のトークンが空の場合、
または未展開のプレースホルダーのような値が残っている場合は、Provision が失敗します。
Provision では外部 API を呼ばないため、`caddy validate` はネットワークに触れません。

### CNAME でチャレンジを委譲する

`example.com` のゾーンが別の場所にある場合は、`_acme-challenge.example.com` を、
ムームードメインで管理しているゾーン（例: `example.net`）に CNAME レコードで向け、
`dns_challenge_override_domain` を指定します。

```caddyfile
example.com {
  tls {
    dns muumuu {env.MUUMUU_PAT}
    dns_challenge_override_domain _acme-challenge.example.net
  }
}
```

JSON では、DNS チャレンジの `override_domain` フィールドを `provider` の隣に書きます。

```json
"dns": {
  "provider": { "name": "muumuu", "api_token": "{env.MUUMUU_PAT}" },
  "override_domain": "_acme-challenge.example.net"
}
```

## 注意

- ムームードメインの DNS レコードの TTL は 3600 秒に固定されています。リクエストで
  TTL を指定しても無視されます。

## ライセンス

MIT
