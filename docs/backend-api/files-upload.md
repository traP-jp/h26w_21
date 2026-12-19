# `POST /api/files`

質問や回答に添付するファイルをアップロードし、メタデータを返します。

## リクエスト

`Content-Type: multipart/form-data` で `file` フィールドに 1 件のファイルを送ります。

| 項目 | 必須 | 内容 |
| --- | --- | --- |
| `file` | 必須 | アップロードするファイル。1 バイト以上 30 MiB 以下。ファイル種別は制限しない。 |

## レスポンス

成功時は `201 Created` で [`FileMeta`](./response-types.md#filemeta) を返します。

## フロントエンド連携

返された `id` を使い、質問や回答の Markdown 本文に `{origin}/files/{id}` を記載します。クライアント側で `traQMarkdownIt` の `embeddingOrigin` に自サービスのオリジンを指定して `render()` を呼ぶと、`embeddings` に `{ type: "file", id }` が抽出され、本文末尾のファイル URL が自動で取り除かれます。

バックエンドは `/files/{fileId}` ルートを持たないため、本文の URL に直接アクセスされたときの表示やダウンロード導線はフロントエンド側で扱います。

## 補足

- 次のいずれかに該当する場合は `400 Bad Request` を返します。
  - `Content-Type` が `multipart/form-data` でない
  - `file` フィールドがない、または複数指定されている
  - `file` 以外の未知のフィールドが含まれている
  - ファイルが 0 バイトである、またはファイル名が不正である
- ファイル名にパス区切り文字（`/`、`\`）が含まれる場合は末尾のファイル名だけを取り出し、制御文字と前後の空白を除いた 1〜255 文字の UTF-8 文字列として保存します。正規化後に空文字列、`.`、または `..` になる場合は `400 Bad Request` を返します。
- MIME タイプはパートの `Content-Type` からパラメータを除いて小文字化した値を優先します。未指定、不正、または `application/octet-stream` の場合は、拡張子、ファイル先頭バイトからの判定、`application/octet-stream` の順に補完します。
- 同じ内容のファイルを複数回アップロードしても別のファイルとして扱い、毎回新しいファイル ID を発行します。
- アップロード後にどの質問や回答にも使われなかったファイルは自動削除しません。不要になった場合は [`DELETE /api/files/{fileId}`](./files-delete.md) で削除します。
- ファイルサイズが 30 MiB を超える場合は `413 Request Entity Too Large` を返します。
- ファイルストレージが無効な場合や一時的に利用できない場合は `503 Service Unavailable` を返します。
