# `POST /api/questions`

新しい質問を投稿します。

## リクエストボディ

| 項目 | 必須 | 内容 |
| --- | --- | --- |
| `title` | 必須 | 空白以外を含む 1 文字以上 120 文字以下のタイトル |
| `body` | 必須 | 1 文字以上 20,000 文字以下の Markdown 本文。空白文字のみもそのまま保存し、空文字列は `400 Bad Request` になる。 |
| `category` | 必須 | `Category` に定義された ID（`creation`、`programming`、`study`、`life`、`relationship`、`other`）を 1 つ指定。大文字と小文字を区別し、検索専用の `all` や未定義の値は `400 Bad Request` になる。 |
| `tags` | 任意 | 表示用の先頭の `#` と前後の空白を除き、改行を含めず、重複を取り除いたタグ名の配列。1 件 1〜32 文字、合計 50 件まで。指定順を保持し、省略時は `[]` として扱う。50 件を超えた指定、重複、不正なタグ名は `400 Bad Request` になる。 |

```json
{
  "title": "Vue の型定義について",
  "body": "型を共有する方法を教えてください。",
  "category": "programming",
  "tags": ["Vue", "TypeScript"]
}
```

## レスポンス

成功時は `201 Created` で作成した [`Question`](./response-types.md#question) を返します。

作成時の初期値は `status` が `open`、`answerCount` と `unreadCount` が `0`、`stamps` が `[]` であり、`createdAt`、`updatedAt`、`lastActivityAt` は同じ日時になります。また、質問者自身に自動で「気になる」が付くため、`interested` が `true`、`interestCount` が `1`、`interestedMembers` が質問者のみの配列になります。質問者本人も後から [`DELETE /api/questions/{questionId}/interest`](./questions-interest-remove.md) で外せます。

## 補足

- 投稿後は返された `id` を使って詳細画面へ移動します。同じ内容を再送すると別の質問が作成されるため、画面遷移に失敗した場合は遷移だけを再試行します。
- 仕様にない項目を含む JSON、空オブジェクト、`null` は `400 Bad Request` になります。
- ベクトル検索が利用できない状態でも質問の投稿は通常どおり成功します。
