# `PATCH /api/questions/{questionId}`

質問者本人が自分の質問のタイトル、本文、カテゴリのうち指定した項目を更新します。

## パスパラメータ

| 項目 | 内容 |
| --- | --- |
| `questionId` | 質問 ID（1 以上 2,147,483,647 以下の整数） |

## リクエストボディ

`title`、`body`、`category` のうち 1 つ以上を指定します。指定された項目だけを更新します。

| 項目 | 必須 | 内容 |
| --- | --- | --- |
| `title` | 任意 | 空白以外を含む 1 文字以上 120 文字以下のタイトル |
| `body` | 任意 | 1 文字以上 20,000 文字以下の Markdown 本文。空白文字のみもそのまま保存し、空文字列は `400 Bad Request` になる。 |
| `category` | 任意 | `Category` に定義された ID（`creation`、`programming`、`study`、`life`、`relationship`、`other`）を 1 つ指定。大文字と小文字を区別し、検索専用の `all` や未定義の値は `400 Bad Request` になる。 |

```json
{
  "title": "Vue の型定義と生成手順について",
  "category": "programming"
}
```

## レスポンス

成功時は `200 OK` で保存した [`Question`](./response-types.md#question) を返します。

## 補足

- 質問の開閉を問わず、質問者本人だけが実行できます。本人以外は `403 Forbidden` を返します。クローズ済みの質問を編集しても再開されず、`status` は `closed` のままです。
- タグの編集は [`PUT /api/questions/{questionId}/tags`](./questions-tags-replace.md)、クローズは [`POST /api/questions/{questionId}/close`](./questions-close.md) で行います。本エンドポイントに `tags` や `status` を含めると `400 Bad Request` になります。
- `questionId` の形式が不正な場合、または空オブジェクト、`null`、仕様にない項目、不正な入力値を送ると `400 Bad Request` になります。
- タイトルまたは本文が実際に変わった場合は、質問の `updatedAt` と `lastActivityAt` をどちらも更新します。カテゴリだけが変わった場合は `updatedAt` のみを更新し、`lastActivityAt` は維持します。指定した値がすべて現在と同じ場合はどちらも維持します。
- 質問が存在しない場合は `404 Not Found` を返します。
- ベクトル検索が利用できない状態でも質問の編集は通常どおり成功します。
