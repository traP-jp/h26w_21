# `GET /api/stamps/{stampId}/image`

指定したスタンプ ID の画像バイナリを traQ から中継して返します。

## パスパラメータ

| 項目 | 内容 |
| --- | --- |
| `stampId` | traQ のスタンプ ID。ハイフン付き 36 文字の UUID 形式。大文字は小文字に正規化して扱う。 |

## レスポンス

成功時は `200 OK` で画像バイナリ（`image/*`）と、以下のレスポンスヘッダーを返します。

| ヘッダー | 値 |
| --- | --- |
| `Content-Type` | 画像の MIME タイプ |
| `Cache-Control` | `private, max-age=86400` |
| `ETag` | 画像コンテンツの識別子 |
| `X-Content-Type-Options` | `nosniff` |
| `Content-Security-Policy` | `default-src 'none'; sandbox` |

リクエストの `If-None-Match` ヘッダーが現在の `ETag` と一致する場合は、画像本体を送らず `304 Not Modified` を返します。

## 補足

- `stampId` がハイフン付き 36 文字の UUID 形式でない場合は `400 Bad Request` を返します。
- 対象のスタンプが traQ に存在しない場合は `404 Not Found` を返します。
- スタンプ連携が無効な場合や、traQ API に接続できない場合は `503 Service Unavailable` を返します。
