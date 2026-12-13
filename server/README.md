# server

Go + Echo + MySQL のバックエンドです。

## できること

- 知恵袋 API：質問・回答の投稿、閲覧、本人による編集、質問の状態変更、プロフィールの取得・更新
- `X-Forwarded-User` の traQ ID で部員を識別（ヘッダーがなければ 401）
- testcontainers を使った MySQL の結合テストを実行可能

API の仕様は [知恵袋 API の説明](../docs/backend-api.md) と [OpenAPI 定義](../openapi/openapi.yaml) を参照してください。

## 開発起動

```bash
mise run server
```

`server` タスクは MySQL を起動し、API を `127.0.0.1:8080` で公開します。サーバーは起動時にマイグレーションを適用します。

API を直接確認する場合は、`X-Forwarded-User` に traQ ID の形式の任意の ID を指定します。開発環境では `mock-admin` が管理者で、他人の質問の状態も変更できます。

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

`server-test` では `testcontainers-go` で MySQL コンテナを起動し、API の結合テストと、マイグレーションを up → down → up で流すテストを実行します。Docker が必要です。

## Migration

マイグレーションは `migrations/` に golang-migrate の形式（`<番号>_<名前>.up.sql` と `.down.sql`）で置きます。SQL ファイルはバイナリに埋め込まれ、サーバーが起動時にまだ適用していないものを番号順に適用します。開発環境でも本番環境でも同じです。

マイグレーションを書き直すために適用を取り消すときは、次のコマンドを使います。最後に適用した 1 つを取り消します。サーバーが次に起動したときに、もう一度適用されます。

```bash
mise run migrate-down
```

push またはマージしたマイグレーションは書き換えず、変更は新しい番号のマイグレーションとして追加します。適用済みの番号は DB に記録されていて、書き換えた SQL は流れ直さないためです。

## 環境変数

- `API_ADDR` (default: `:8080`)
- `DB_DSN` (default: `app:app@tcp(localhost:3306)/app?parseTime=true&multiStatements=true`)
- `ASSETS_DIR` (指定時は静的配信)
- `QA_ADMIN_USERS` は管理者の traQ ID のカンマ区切りリスト。

## 主なディレクトリ

- `main.go`: エントリポイント
- `handler`: API handler 実装
  - `routes.go`: すべてのエンドポイントの登録
  - `auth.go`: `X-Forwarded-User` による部員の識別と管理者の判定
  - `request.go`: リクエストの読み取りと入力チェック
  - `models.go`: レスポンスの型と DB の行からの変換
  - `profile.go` / `questions.go` / `answers.go`: 各エンドポイントのハンドラー
- `migrations`: DB migration と、それを起動時に適用する処理
- `testutil`: テスト用の MySQL コンテナの起動と接続
