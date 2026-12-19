# `POST /api/questions/{questionId}/interest`

質問に閲覧者自身の「気になる」を付けます。

## パスパラメータ

| 項目 | 内容 |
| --- | --- |
| `questionId` | 質問 ID（1 以上 2,147,483,647 以下の整数） |

## レスポンス

成功時は `200 OK` で操作後の [`QuestionReactions`](./response-types.md#questionreactions) を返します。本操作の成功後は `interested` が `true` になります。

## 補足

- リクエストボディなしで送ります。
- 質問者本人も操作でき、閉じた質問にも付けられます。
- 新たに付けた時点までに存在する回答は既読扱いになり、`unreadCount` は `0` から始まります。
- 既に付けている状態で再送しても、「気になる」は部員ごとに 1 つまでで、付けた日時（`interestedMembers` の並び順）と既読状態（`unreadCount`）を維持したまま `200 OK` と操作後の [`QuestionReactions`](./response-types.md#questionreactions) を返します。スタンプには影響しません。
- 「気になる」の付与では、質問の `updatedAt` と `lastActivityAt` はどちらも変わりません。
- `questionId` の形式が不正な場合は `400 Bad Request`、質問が存在しない場合は `404 Not Found` を返します。
