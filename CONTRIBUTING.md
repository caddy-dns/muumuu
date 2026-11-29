# Contributing

Thank you for your interest in caddy-dns/muumuu.

## Conventions

- Code comments are written in English. Every exported identifier has a godoc comment. Identifiers are English. Indentation follows `gofmt`.
- Error messages are written in English and must never include the value of the API token.
- The README and the specification are maintained in two languages: English (`README.md`, `docs/spec.md`) is the source of truth, and Japanese (`README.ja.md`, `docs/spec.ja.md`) is a full translation. When you change one, you must update both language versions in the same pull request, and their contents must stay identical.
- The license is MIT (author Yoshinori Ishii, 2026).
- Commit messages follow [Conventional Commits](https://www.conventionalcommits.org/) (`feat:`, `fix:`, `docs:`, `chore:`, and so on).

## Before opening a pull request

Run all of the following and make sure they pass:

```bash
gofmt -l .          # must print nothing
go vet ./...
go test -race ./...
```

To check that the module builds into Caddy, embed your working copy with xcaddy (the path is an example):

```bash
xcaddy build v2.11.9 --with github.com/caddy-dns/muumuu=/path/to/muumuu
./caddy list-modules | grep dns.providers.muumuu
```

If you change behavior, update `docs/spec.md` and `docs/spec.ja.md` together with the tests.

---

## 日本語の要約

- コード内のコメントは英語で書きます。公開する識別子には godoc のコメントを付けます。エラー文も英語で、API トークンの値を含めません。インデントは `gofmt` に従います。
- README と仕様は英語（`README.md`、`docs/spec.md`）が正本で、日本語版（`README.ja.md`、`docs/spec.ja.md`）はその全文の翻訳です。どちらかを直す時は、同じ PR で両方の言語版を直し、中身を一致させてください。
- ライセンスは MIT（著作者 Yoshinori Ishii、2026 年）です。
- コミットメッセージは Conventional Commits に従います。
- PR の前に `gofmt -l .`（出力が空であること）、`go vet ./...`、`go test -race ./...` を通してください。Caddy へのビルドの確認は、xcaddy で作業コピーを `--with github.com/caddy-dns/muumuu=<パス>` で組み込みます。
- 挙動を変える時は、試験と合わせて `docs/spec.md` と `docs/spec.ja.md` も直してください。
