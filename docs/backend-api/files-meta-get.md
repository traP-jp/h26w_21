# `GET /api/files/{fileId}/meta`

指定したファイル ID のメタデータを返します。

## パスパラメータ

| 項目 | 内容 |
| --- | --- |
| `fileId` | ファイル ID。ハイフン付き 36 文字の UUID 形式。大文字は小文字に正規化して扱う。 |

## レスポンス

成功時は `200 OK` で [`FileMeta`](./response-types.md#filemeta) を返します。

## 補足

- 本体取得と異なり、`Cache-Control: private, no-store` を返します。
- アップロード者の表示名を変更（`PATCH /api/me`）すると、`uploader.displayName` にも反映されます。
- `fileId` がハイフン付き 36 文字の UUID 形式でない場合は `400 Bad Request` を返します。
- 対象のファイルが存在しない場合は `404 Not Found` を返します。
- ファイルストレージが無効な場合や一時的に利用できない場合は `503 Service Unavailable` を返します。
