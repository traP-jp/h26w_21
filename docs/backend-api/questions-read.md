# `POST /api/questions/{questionId}/read`

閲覧者自身が「気になる」を付けている質問について、現時点までに存在するすべての回答を既読にします。

## パスパラメータ

| 項目 | 内容 |
| --- | --- |
| `questionId` | 質問 ID（1 以上 2,147,483,647 以下の整数） |

## レスポンス

成功時は `200 OK` で操作後の [`QuestionReactions`](./response-types.md#questionreactions) を返します。本操作の成功後は `unreadCount` が `0` になります。

## 補足

- リクエストボディなしで送ります。
- 閲覧者が「気になる」を付けていない質問に対して呼び出した場合も、状態を変更せずに `200 OK` で現在の [`QuestionReactions`](./response-types.md#questionreactions) を返します。
- 既読化では、質問の `updatedAt` と `lastActivityAt` はどちらも変わりません。スタンプや「気になる」の付与状態にも影響しません。
- `questionId` の形式が不正な場合は `400 Bad Request`、質問が存在しない場合は `404 Not Found` を返します。
