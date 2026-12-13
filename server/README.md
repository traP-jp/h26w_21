# server

Go + Echo + MySQL のバックエンドです。

## できること

- 質問・回答の投稿、閲覧、本人編集、質問の状態変更、プロフィールの取得・更新
- `POST /initialize` でサンプルのスキーマ再作成と初期データ投入
- feed / members / tasks API を提供
- `X-Forwarded-User` middleware を SOFT/HARD で切り替え可能
- testcontainers を使った e2e テストを実行可能

## 開発起動

```bash
mise run server
```

`server` タスクは MySQL を起動し、マイグレーション完了後に API を `127.0.0.1:8080` で公開します。知恵袋 API の仕様は [OpenAPI 定義](../openapi/openapi.yaml) を参照してください。サンプルの `/initialize` とは別のテーブルに投稿を保存します。

開発環境では `mock-alice`、`mock-bob`、`mock-admin` を使えます。`mock-admin` には質問の状態変更権限があります。API を直接確認する場合は、登録済みの ID を指定します。

```bash
curl -H 'X-Forwarded-User: mock-alice' http://127.0.0.1:8080/api/me
curl -H 'X-Forwarded-User: mock-alice' -H 'Content-Type: application/json' \
  -d '{"title":"最初の質問","body":"Markdown で質問を書けます。"}' \
  http://127.0.0.1:8080/api/questions
```

## Build / Test

```bash
mise run server-build
mise run server-test
```

`server-test` では `testcontainers-go` による MySQL コンテナ e2e を含みます。

## Migration

```bash
mise run migrate-up
mise run migrate-down
```

## 環境変数

- `API_ADDR` (default: `:8080`)
- `DB_DSN` (default: `app:app@tcp(localhost:3306)/app?parseTime=true&multiStatements=true`)
- `AUTH_MODE` (`SOFT` or `HARD`, default: `SOFT`)
- `ASSETS_DIR` (指定時は静的配信)
- `QA_DEV_USERS` はローカル専用のモック traQ ID のカンマ区切りリスト。未設定時は知恵袋 API でモック部員を受け付けない。
- `QA_ADMIN_USERS` は管理者の traQ ID のカンマ区切りリスト。

## 主なディレクトリ

- `cmd/api`: エントリポイント
- `internal/handler`: API handler 実装
- `internal/middleware/authx`: 認証関連 middleware
- `migrations`: DB migration
- `internal/gen/openapi`: OpenAPI 生成物
