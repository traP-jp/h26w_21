# `POST /api/questions/{questionId}/answers`

指定した質問に回答を投稿します。

## パスパラメータ

| 項目 | 内容 |
| --- | --- |
| `questionId` | 回答先の質問 ID（1 以上 2,147,483,647 以下の整数） |

## リクエストボディ

| 項目 | 必須 | 内容 |
| --- | --- | --- |
| `body` | 必須 | 1 文字以上 20,000 文字以下の Markdown 本文。空白文字のみもそのまま保存し、空文字列は `400 Bad Request` になる。 |

```json
{
  "body": "openapi-typescript で生成できます。"
}
```

## レスポンス

成功時は `201 Created` で作成した [`Answer`](./response-types.md#answer) を返します。

作成時は `updatedAt` が `createdAt` と同じ日時になり、`reactions` の初期値は `{"hearted": false, "stamps": []}` です。

## 補足

- 質問の開閉を問わず、質問者を含む全部員が回答できます。同じ部員からの投稿を含め、成功したリクエストごとに新しい回答を作成します。
- 回答を投稿すると、質問の `answerCount` が 1 増え、質問の `lastActivityAt` が更新されます。質問の `status` と `updatedAt` は変わりません。クローズ済みの質問に回答しても再開されません。
- 回答者以外でこの質問に「気になる」を付けている部員では、`unreadCount` が 1 増えます。回答者自身の `unreadCount` は増えません。
- 質問者への回答通知は未実装です。
- `questionId` の形式が不正な場合、または `body` が欠けている・空文字列・文字数の上限を超える・仕様にない項目を含む場合は `400 Bad Request` を返します。
- 質問が存在しない場合は `404 Not Found` を返します。
- ベクトル検索が利用できない状態でも回答の投稿は通常どおり成功します。
