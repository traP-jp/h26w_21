# `DELETE /api/questions/{questionId}/stamps/{stampId}`

質問に自分が付けたスタンプを取り消します。

## パスパラメータ

| 項目 | 内容 |
| --- | --- |
| `questionId` | 質問 ID（1 以上 2,147,483,647 以下の整数） |
| `stampId` | traQ のスタンプ ID。ハイフン付き 36 文字の UUID 形式。大文字は小文字に正規化して扱う。 |

## レスポンス

成功時は `200 OK` で操作後の [`QuestionReactions`](./response-types.md#questionreactions) を返します。

### 取り消し後の `stamps` の変化

| 取り消し前の状態 | 操作後の `stamps` |
| --- | --- |
| 自分と他の部員が付けている | 対象の `count` から自分の回数分が減り、`myCount` は `0`、`stamped` は `false` になり、`members` から自分の要素が除かれる |
| 自分だけが付けている | 対象の要素を配列から除く。残りがなければ `[]` を返す |
| 自分は付けていない | 変化なし |

## 補足

- リクエストボディなしで送ります。
- 指定したスタンプのうち、自分が付けた分をすべて取り消します。質問者本人も操作でき、閉じた質問からも取り消せます。自分が付けていない場合も回数を変えず `200 OK` を返します。他の部員のスタンプ、他の種類のスタンプ、「気になる」には影響しません。
- traQ 側で後から削除されたスタンプでも取り消せるよう、削除時は traQ への存在確認を行いません。
- `stamps` の集計と並び順の規則は [`QuestionReactions`](./response-types.md#questionreactions) を参照してください。
- スタンプの取り消しでは、質問の `updatedAt` と `lastActivityAt` はどちらも変わりません。
- `questionId` または `stampId` の形式が不正な場合は `400 Bad Request`、質問が存在しない場合は `404 Not Found` を返します。
