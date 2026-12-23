# server

Go + Echo + MySQL のバックエンドです。[OpenAPI 定義](../openapi/openapi.yaml) および [バックエンド API 仕様](../docs/backend-api.md) に合わせて実装しています。

## 開発起動

```bash
mise run server
```

`server` タスクは MySQL を起動し、API を `127.0.0.1:8080` で公開します。サーバーは起動時に DB を `schema/schema.sql` の形に合わせます。フロントエンドの開発用プロキシを含めたローカル開発での利用方法は [ローカル開発での利用](../docs/local-dev.md) を参照してください。

API を直接確認する場合は、`X-Forwarded-User` に traQ ID の形式の任意の ID を指定します。

```bash
curl -H 'X-Forwarded-User: mock-alice' http://127.0.0.1:8080/api/me
curl -H 'X-Forwarded-User: mock-alice' -H 'Content-Type: application/json' \
  -d '{"title":"最初の質問","body":"Markdown で質問を書けます。","category":"programming"}' \
  http://127.0.0.1:8080/api/questions
```

## Build / Test

```bash
mise run server-build
mise run server-test
```

`server-test` では `testcontainers-go` で MySQL コンテナを起動し、API の結合テストと、スキーマの反映に関する sqldef の振る舞いを確かめるテストを実行します。Docker が必要です。

## DB スキーマ

DB の形は `schema/schema.sql` の `CREATE TABLE` で宣言し、サーバーが起動時に [sqldef](https://github.com/sqldef/sqldef) で DB に反映します。変更の手順と注意点は [DB スキーマの変更](../docs/migration.md) を参照してください。

## 環境変数

DB の接続情報には、NeoShowcase が MariaDB を使うアプリに自動で設定する `NS_MARIADB_*` をそのまま使います。未設定のときはローカル開発用の値で接続します。

| 環境変数 | 既定値 | 内容 |
| --- | --- | --- |
| `API_ADDR` | `:8080` | サーバーのリッスンアドレス |
| `NS_MARIADB_HOSTNAME` | `localhost` | MySQL のホスト名 |
| `NS_MARIADB_PORT` | `3306` | MySQL のポート番号 |
| `NS_MARIADB_USER` | `app` | MySQL のユーザー名 |
| `NS_MARIADB_PASSWORD` | `app` | MySQL のパスワード |
| `NS_MARIADB_DATABASE` | `app` | MySQL のデータベース名 |
| `ASSETS_DIR` | なし | 指定時に静的ファイルと SPA のフォールバックを配信するディレクトリ。絶対パス・相対パスどちらも指定でき、相対パスはサーバーの実行ディレクトリ（`mise run server` では `server/`）基準で解決される。本番用のコンテナイメージ（Dockerfile）では `/app/assets` が設定されており、ビルド済みのフロントエンドをそのまま配信する。 |
| `EMBEDDING_PROVIDER` | `http` | ベクトル検索の埋め込みプロバイダ。`http` は外部のテキスト埋め込み API を使い、`fake` はローカル用の簡易ベクトル生成で動作する。`disabled` はベクトル検索を無効化する。 |
| `EMBEDDING_API_BASE_URL` | なし | `EMBEDDING_PROVIDER=http` のときに必須となる、外部のテキスト埋め込み API のベース URL。末尾に `/v1/embeddings/text` が自動で付与される。詳細は[外部のテキスト埋め込み API の要件](#外部のテキスト埋め込み-api-の要件)を参照。 |
| `EMBEDDING_API_KEY` | なし | 外部のテキスト埋め込み API の認証キー。設定時は `Authorization: Bearer <EMBEDDING_API_KEY>` ヘッダーで送信する。 |
| `VECTOR_SEARCH_MIN_SCORE` | `0.4` | ベクトル検索で一致とみなす類似度の下限値。`-1` から `1` の数値で指定する。 |
| `TRAQ_STAMP_PROVIDER` | `traq` | スタンプ連携のプロバイダ。`traq` は traQ API を使い、`fake` は固定ダミースタンプとダミー PNG 画像を返す。`disabled` はスタンプ連携を無効化する。 |
| `TRAQ_BOT_ACCESS_TOKEN` | なし | `TRAQ_STAMP_PROVIDER=traq` のときに必須となる traQ BOT のアクセストークン |
| `TRAQ_API_BASE_URL` | `https://q.trap.jp/api/v3` | traQ API のベース URL。スタンプ連携と Webhook 通知で使う。 |
| `TRAQ_WEBHOOK_ID` | なし | 質問・回答の投稿を通知する traQ Webhook の ID。未設定なら通知しない。 |
| `TRAQ_WEBHOOK_SECRET` | なし | traQ Webhook のシークレット。指定すると本文の署名（`X-TRAQ-Signature`）を付けて送る。 |
| `APP_BASE_URL` | なし | `TRAQ_WEBHOOK_ID` を指定したときに必須となる、通知に載せる質問へのリンクの起点（例: `https://example.trap.show`） |
| `FILE_STORAGE_PROVIDER` | `r2` | ファイル保存先のプロバイダ。`r2` は Cloudflare R2 を使い、`local` はローカルディレクトリに保存する。`disabled` はファイル機能を無効化する。 |
| `FILE_STORAGE_LOCAL_DIR` | `uploads` | `FILE_STORAGE_PROVIDER=local` のときのファイル保存先ディレクトリ。絶対パス・相対パスどちらも指定でき、相対パスはサーバーの実行ディレクトリ（`mise run server` では `server/`）基準で解決される。 |
| `R2_ACCOUNT_ID` | なし | Cloudflare R2 のアカウント ID。`R2_ENDPOINT` 省略時に `https://<R2_ACCOUNT_ID>.r2.cloudflarestorage.com` を組み立てる。両方指定した場合は `R2_ENDPOINT` を優先する。 |
| `R2_ENDPOINT` | `https://<R2_ACCOUNT_ID>.r2.cloudflarestorage.com` | Cloudflare R2（S3 互換 API）のエンドポイント URL |
| `R2_BUCKET` | なし | `FILE_STORAGE_PROVIDER=r2` のときに必須となるバケット名 |
| `R2_ACCESS_KEY_ID` | なし | `FILE_STORAGE_PROVIDER=r2` のときに必須となるアクセスキー ID |
| `R2_SECRET_ACCESS_KEY` | なし | `FILE_STORAGE_PROVIDER=r2` のときに必須となるシークレットアクセスキー |

既定では `EMBEDDING_API_BASE_URL`、`TRAQ_BOT_ACCESS_TOKEN`、および Cloudflare R2 の認証情報が必須です。外部 API の設定を用意せずにローカルで起動する場合は、各プロバイダにローカル用（`fake` / `local`）または `disabled` を指定します。

```bash
TRAQ_STAMP_PROVIDER=fake FILE_STORAGE_PROVIDER=local EMBEDDING_PROVIDER=fake mise run server
```

起動後は `vectorQuery` を付けて質問一覧を取得できます。

```bash
curl -H 'X-Forwarded-User: mock-alice' \
  'http://127.0.0.1:8080/api/questions?vectorQuery=%E6%9C%80%E5%88%9D%E3%81%AE%E8%B3%AA%E5%95%8F'
```

### 外部のテキスト埋め込み API の要件

`EMBEDDING_PROVIDER=http`（既定）を使う場合、サーバーは `EMBEDDING_API_BASE_URL` の末尾に `/v1/embeddings/text` を連結した URL へリクエストを送ります。OpenAI 互換 API ではなく、次の仕様を満たすエンドポイントが必要です。

| 項目 | 要件 |
| --- | --- |
| ベース URL | `http` または `https` の URL で、クエリ文字列とフラグメントを含めない。例: `http://embedding-server:8000` |
| リクエスト | `POST {EMBEDDING_API_BASE_URL}/v1/embeddings/text` に `Content-Type: application/json` で `{"text": "..."}` を送信する。テキストは前後の空白を除いたうえで最大 8192 文字（Unicode コードポイント数）に切り詰める。 |
| 認証 | `EMBEDDING_API_KEY` を設定した場合、`Authorization: Bearer <EMBEDDING_API_KEY>` ヘッダーを付与する。 |
| 成功レスポンス | ステータス `200` で `{"vector": [0.1, ...]}` を返す。`vector` は空でなく、ゼロベクトルでない浮動小数点数の配列とし、レスポンス本文は 4 MiB 以内とする。 |
| エラーレスポンス | `429`・`503` は `Retry-After` ヘッダー（秒数または HTTP 日時）に従って再試行する。`400`・`422` は再試行しない。 |

### スタンプ画像のキャッシュ

`TRAQ_STAMP_PROVIDER=traq`（既定）で取得したスタンプ画像は、メモリとローカルディスクの 2 段の LRU キャッシュに保持します。

| 層 | 上限 | 保存先 | 有効期限・無効化 |
| --- | --- | --- | --- |
| L1（インメモリ） | 64 MiB | サーバープロセス内メモリ | 取得から 1 時間、またはスタンプ一覧更新時に `fileId` の変更・削除を検知した時点で無効化 |
| L2（ローカルディスク） | 512 MiB | OS の一時ディレクトリ（`os.TempDir()`）配下のプロセス固有ディレクトリ | L1 と同じ。サーバー終了時にディレクトリごと削除し、書き込みできない環境では L1 のみで動作を継続 |

上限を超える単一画像はキャッシュせずそのまま返します。

## 主なディレクトリ

- `main.go`: エントリポイント
- `handler`: API handler 実装
  - `handler.go`: `Handler` の構築とトランザクション管理
  - `routes.go`: すべてのエンドポイントの登録
  - `auth.go`: `X-Forwarded-User` による部員の識別
  - `request.go`: リクエストの読み取りと入力チェック
  - `models.go`: レスポンスの型と DB の行からの変換
  - `embedding.go`: 埋め込み API クライアント、`FakeEmbedder`、および float16 変換
  - `vector_index.go`: ベクトルのインメモリ保持、類似度検索、およびバックグラウンド同期ワーカー
  - `stamps.go`: traQ スタンプ一覧のキャッシュ・補完・存在確認およびスタンプ画像のキャッシュ・中継配信
  - `webhook.go`: 質問・回答の投稿を traQ Webhook に通知する処理
  - `files.go`: Cloudflare R2・ローカルファイルストレージのアダプターおよびファイルのアップロード・メタデータ取得・中継配信・削除
  - `profile.go` / `questions.go` / `tags.go` / `question_reactions.go` / `answers.go` / `answer_reactions.go`: 各エンドポイントのハンドラー
- `schema`: DB スキーマ（`schema.sql`）と、それを起動時に反映する処理
- `testutil`: テスト用の MySQL コンテナの起動と接続
