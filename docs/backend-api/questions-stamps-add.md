# `POST /api/questions/{questionId}/stamps/{stampId}`

質問に traQ スタンプを付けます。

## パスパラメータ

| 項目 | 内容 |
| --- | --- |
| `questionId` | 質問 ID（1 以上 2,147,483,647 以下の整数） |
| `stampId` | traQ のスタンプ ID。ハイフン付き 36 文字の UUID 形式。大文字は小文字に正規化して扱う。 |

## レスポンス

成功時は `200 OK` で操作後の [`QuestionReactions`](./response-types.md#questionreactions) を返します。対象スタンプの `count` が 1 増え、`stamped` は `true` になり、`members` の自分の要素の `count` が 1 増えます（未付与なら末尾に追加されます）。

## 補足

- リクエストボディなしで送ります。
- 同じ部員が同じ質問に同じスタンプを複数回、または複数種類の traQ スタンプを付けられます。1 回のリクエストで 1 種類を 1 回分追加します。質問者本人も操作でき、閉じた質問にも付けられます。
- 他のスタンプや「気になる」には影響しません。
- `stamps` の集計と並び順の規則は [`QuestionReactions`](./response-types.md#questionreactions) を参照してください。
- スタンプの付与では、質問の `updatedAt` と `lastActivityAt` はどちらも変わりません。
- `questionId` または `stampId` の形式が不正な場合は `400 Bad Request` を返します。
- 質問が存在しない場合、または指定した `stampId` が traQ に存在しない場合は `404 Not Found` を返します。traQ で新規追加された直後のスタンプは、サーバー側のスタンプ一覧キャッシュの再取得間隔により一時的に `404 Not Found` になることがあります。
- キャッシュ未取得の状態で traQ API に接続できない場合は `503 Service Unavailable` を返します。
