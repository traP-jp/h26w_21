# `POST /api/answers/{answerId}/heart`

質問者本人が自分の質問に付いた回答へハートを付けます。

## パスパラメータ

| 項目 | 内容 |
| --- | --- |
| `answerId` | 回答 ID（1 以上 2,147,483,647 以下の整数） |

## レスポンス

成功時は `200 OK` で操作後の [`AnswerReactions`](./response-types.md#answerreactions) を返します。本操作の成功後は `hearted` が `true` になります。

## 補足

- リクエストボディなしで送ります。
- 質問者本人だけが実行でき、質問者自身が投稿した回答にも付けられます。質問の開閉は問いません。質問者以外は `403 Forbidden` を返します。
- 既にハートが付いている状態で再送しても、`200 OK` で `hearted: true` の [`AnswerReactions`](./response-types.md#answerreactions) を返します。スタンプには影響しません。
- 画面では、質問の `permissions.isAuthor` が `true` のときに、各回答の `reactions.hearted` が `false` なら付与、`true` なら取り消しを表示します。
- ハートの付与では、質問および回答の `updatedAt` や質問の `lastActivityAt` は変わりません。
- `answerId` の形式が不正な場合は `400 Bad Request`、回答が存在しない場合は `404 Not Found` を返します。
