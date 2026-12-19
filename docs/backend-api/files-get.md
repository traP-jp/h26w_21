# `GET /api/files/{fileId}`

指定したファイル ID のバイナリ本体をストレージから中継して返します。

## パスパラメータ

| 項目 | 内容 |
| --- | --- |
| `fileId` | ファイル ID。ハイフン付き 36 文字の UUID 形式。大文字は小文字に正規化して扱う。 |

## レスポンス

成功時は `200 OK` でファイルのバイナリ本体と、以下のレスポンスヘッダーを返します。

| ヘッダー | 値 |
| --- | --- |
| `Content-Type` | 保存されている MIME タイプ |
| `Content-Length` | ファイルサイズ（バイト数） |
| `Content-Disposition` | `attachment; filename=...`（ダウンロードを促す指定） |
| `Cache-Control` | `private, max-age=86400` |
| `X-Content-Type-Options` | `nosniff` |
| `Content-Security-Policy` | `default-src 'none'; sandbox` |

## 補足

- HTML や SVG による Stored XSS を防ぐため、ファイル種別にかかわらず常に `Content-Disposition: attachment` とサンドボックス用のセキュリティヘッダーを付与します。`<img>` タグなどでの画像プレビューはこのヘッダーが付いていても動作します。
- 非 ASCII 文字を含むファイル名は RFC 5987 形式（`filename*=utf-8''...`）でエンコードします。
- `Range` ヘッダーによる部分取得や条件付き GET（`304 Not Modified`）には対応しておらず、常に `200 OK` でファイル全体を返します。
- `fileId` がハイフン付き 36 文字の UUID 形式でない場合は `400 Bad Request` を返します。
- 対象のファイルが存在しない場合は `404 Not Found` を返します。
- ファイルストレージが無効な場合や一時的に利用できない場合は `503 Service Unavailable` を返します。
