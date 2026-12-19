# `DELETE /api/questions/{questionId}/interest`

質問に付けた閲覧者自身の「気になる」を外します。

## パスパラメータ

| 項目 | 内容 |
| --- | --- |
| `questionId` | 質問 ID（1 以上 2,147,483,647 以下の整数） |

## レスポンス

成功時は `200 OK` で操作後の [`QuestionReactions`](./response-types.md#questionreactions) を返します。本操作の成功後は `interested` が `false`、`unreadCount` が `0` になります。

## 補足

- リクエストボディなしで送ります。
- 質問者本人も操作でき、閉じた質問からも外せます。
- 付けていない状態で送っても、`200 OK` と操作後の [`QuestionReactions`](./response-types.md#questionreactions) を返します。スタンプには影響しません。
- 「気になる」の取り消しでは、質問の `updatedAt` と `lastActivityAt` はどちらも変わりません。
- `questionId` の形式が不正な場合は `400 Bad Request`、質問が存在しない場合は `404 Not Found` を返します。
