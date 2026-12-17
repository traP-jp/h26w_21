# `POST /api/answers/{answerId}/stamps/{stampId}`

回答に traQ スタンプを付けます。

## パスパラメータ

| 項目 | 内容 |
| --- | --- |
| `answerId` | 回答 ID（1 以上 2,147,483,647 以下の整数） |
| `stampId` | traQ のスタンプ ID。ハイフン付き 36 文字の UUID 形式。大文字は小文字に正規化して扱う。 |

## レスポンス

成功時は `200 OK` で操作後の [`AnswerReactions`](./response-types.md#answerreactions) を返します。対象スタンプの `stamped` は `true` になります。

## 補足

- リクエストボディなしで送ります。
- 同じ部員が同じ回答に複数種類の traQ スタンプを付けられます。1 回のリクエストで 1 種類を指定します。質問の開閉を問わず、全部員が操作できます。
- 同じ部員が同じ `stampId` を再送しても人数は増えず、`200 OK` で対象の `stamped` が `true` の [`AnswerReactions`](./response-types.md#answerreactions) を返します。他のスタンプやハートには影響しません。
- `stamps` の集計と並び順の規則は [`StampReaction`](./response-types.md#stampreaction) を参照してください。
- スタンプの付与では、質問および回答の `updatedAt` や質問の `lastActivityAt` は変わりません。
- `answerId` または `stampId` の形式が不正な場合は `400 Bad Request` を返します。
- 回答が存在しない場合、または指定した `stampId` が traQ に存在しない場合は `404 Not Found` を返します。traQ で新規追加された直後のスタンプは、サーバー側のスタンプ一覧キャッシュの再取得間隔により一時的に `404 Not Found` になることがあります。
- キャッシュ未取得の状態で traQ API に接続できない場合は `503 Service Unavailable` を返します。
