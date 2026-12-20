# ローカル開発での利用

ブラウザーからは Vite の開発用プロキシを通して同じオリジンの `/api` を呼び出します。プロキシが認証ヘッダーを自動で付けます。[クライアントの起動手順](../client/README.md)

バックエンドの起動は、リポジトリのルートから `mise run server` を実行します。起動すると `http://127.0.0.1:8080` で API を呼び出せます。[サーバーの起動手順](../server/README.md)

ベクトル検索は既定で `EMBEDDING_API_BASE_URL` を要求し、未設定のまま起動するとエラーになります。ローカルで外部の埋め込み API を用意せずに起動する場合は `EMBEDDING_PROVIDER=fake` または `disabled` を指定します。

| 環境変数 | 内容 |
| --- | --- |
| `EMBEDDING_PROVIDER` | 既定は `http`。`fake` を指定すると外部 API を使わずローカル用の簡易ベクトル生成で動作する。`disabled` を指定するとベクトル検索を無効化し、`vectorQuery` を指定した検索で `503` を返す。 |
| `EMBEDDING_API_BASE_URL` | `EMBEDDING_PROVIDER=http` のときに必須となる、外部のテキスト埋め込み API のベース URL。API 要件の詳細は [server/README.md](../server/README.md#外部のテキスト埋め込み-api-の要件) を参照。 |
| `EMBEDDING_API_KEY` | 外部のテキスト埋め込み API の認証キー。設定時は `Authorization: Bearer <EMBEDDING_API_KEY>` ヘッダーで送信する。 |
| `VECTOR_SEARCH_MIN_SCORE` | ベクトル検索で一致とみなす類似度の下限値。`-1` から `1` の数値で指定し、省略時は `0.4` になる。 |

スタンプ連携は既定で traQ BOT トークンを要求し、未設定のまま起動するとエラーになります。ローカルでトークンを用意せずに起動する場合は `TRAQ_STAMP_PROVIDER=fake` または `disabled` を指定します。

| 環境変数 | 内容 |
| --- | --- |
| `TRAQ_STAMP_PROVIDER` | 既定は `traq`。`fake` を指定するとローカル開発用の固定ダミースタンプとダミー PNG 画像を返す。`disabled` を指定するとスタンプ連携を無効化し、`GET /api/stamps` と `GET /api/stamps/{stampId}/image` は `503`、スタンプ付与時の存在確認はスキップする。 |
| `TRAQ_BOT_ACCESS_TOKEN` | `TRAQ_STAMP_PROVIDER=traq` のときに必須となる traQ BOT のアクセストークン |
| `TRAQ_API_BASE_URL` | traQ API のベース URL。省略時は `https://q.trap.jp/api/v3` になる。 |

ファイルストレージは既定で Cloudflare R2 の認証情報を要求し、未設定のまま起動するとエラーになります。ローカルで R2 を用意せずに起動する場合は `FILE_STORAGE_PROVIDER=local` または `disabled` を指定します。

| 環境変数 | 内容 |
| --- | --- |
| `FILE_STORAGE_PROVIDER` | 既定は `r2`。`local` を指定するとローカルディレクトリにファイルを保存する。`disabled` を指定するとファイル機能を無効化し、各 `/api/files` エンドポイントで `503` を返す。 |
| `FILE_STORAGE_LOCAL_DIR` | `FILE_STORAGE_PROVIDER=local` のときの保存先ディレクトリ。絶対パス・相対パスどちらも指定でき、相対パスはサーバーの実行ディレクトリ基準で解決される。省略時は `uploads`（`mise run server` では `server/uploads`）を使う。 |
| `R2_ACCOUNT_ID` | Cloudflare R2 のアカウント ID。`R2_ENDPOINT` 省略時に `https://<R2_ACCOUNT_ID>.r2.cloudflarestorage.com` を組み立てる。両方指定した場合は `R2_ENDPOINT` を優先する。 |
| `R2_ENDPOINT` | Cloudflare R2（S3 互換 API）のエンドポイント URL。省略時は `https://<R2_ACCOUNT_ID>.r2.cloudflarestorage.com` になる。 |
| `R2_BUCKET` | Cloudflare R2 のバケット名（`r2` 指定時は必須） |
| `R2_ACCESS_KEY_ID` | Cloudflare R2 のアクセスキー ID（`r2` 指定時は必須） |
| `R2_SECRET_ACCESS_KEY` | Cloudflare R2 のシークレットアクセスキー（`r2` 指定時は必須） |

Vite の開発用プロキシは `/api` をバックエンドに転送し、次の環境変数で動作を変更できます。設定を変更したら Vite を再起動します。[クライアント設定](../client/README.md#開発) · [Vite のプロキシ設定](https://vite.dev/config/server-options#server-proxy)

| 環境変数 | 内容 |
| --- | --- |
| `QA_DEV_TRAQ_ID` | プロキシが `X-Forwarded-User` に上書きする traQ ID。既定値は `mock-alice`。 |
| `QA_DEV_API_TARGET` | `/api` の転送先 |

## 直接呼び出す場合

ローカルで API を直接呼び出すときは、すべての操作に `X-Forwarded-User` で traQ ID を渡します。traQ ID の形式であれば任意の ID を使えます。

以下は API を直接呼び出す例です。

```bash
curl -H 'X-Forwarded-User: mock-alice' \
  http://127.0.0.1:8080/api/questions

curl -H 'X-Forwarded-User: mock-alice' -H 'Content-Type: application/json' \
  -d '{"title":"最初の質問","body":"Markdown で質問を書けます。","category":"programming"}' \
  http://127.0.0.1:8080/api/questions
```
