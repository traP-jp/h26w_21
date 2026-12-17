# `DELETE /api/answers/{answerId}/heart`

質問者本人が自分の質問に付いた回答のハートを取り消します。

## パスパラメータ

| 項目 | 内容 |
| --- | --- |
| `answerId` | 回答 ID（1 以上 2,147,483,647 以下の整数） |

## レスポンス

成功時は `200 OK` で操作後の [`AnswerReactions`](./response-types.md#answerreactions) を返します。本操作の成功後は `hearted` が `false` になります。

## 補足

- リクエストボディなしで送ります。
- 質問者本人だけが実行でき、質問の開閉は問いません。質問者以外は `403 Forbidden` を返します。
- ハートが付いていない状態で送っても、`200 OK` で `hearted: false` の [`AnswerReactions`](./response-types.md#answerreactions) を返します。スタンプはそのまま残ります。
- 画面では、質問の `permissions.isAuthor` が `true` のときに、各回答の `reactions.hearted` が `true` なら取り消し、`false` なら付与を表示します。
- ハートの取り消しでは、質問および回答の `updatedAt` や質問の `lastActivityAt` は変わりません。
- `answerId` の形式が不正な場合は `400 Bad Request`、回答が存在しない場合は `404 Not Found` を返します。
