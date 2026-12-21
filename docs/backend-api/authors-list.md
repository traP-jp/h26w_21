# `GET /api/authors`

質問を投稿した部員の入力補完候補を取得します。

## クエリパラメータ

| パラメータ | 必須 | 既定値 | 内容 |
| --- | --- | --- | --- |
| `query` | 必須 | なし | 質問者の traQ ID（先頭の `@` を除く）または現在の表示名の一部。前後の空白を含め 1 文字以上 32 文字以下で、前後の空白を除いて部分一致で照合する。省略、空文字、空白のみ、上限を超えた値、複数指定は `400 Bad Request` になる。 |
| `limit` | 任意 | `10` | 返す件数の上限。1 以上 50 以下の整数。空文字、不正な値、範囲外の値、複数指定は `400 Bad Request` になる。 |

## レスポンス

成功時は `200 OK` で `AuthorList` を返します。該当なしの場合は `items` が空配列になります。

| 項目 | 内容 |
| --- | --- |
| `items` | [`MemberProfile`](./response-types.md#memberprofile) の配列（最大 50 件）。traQ ID ごとに 1 件にまとめ、元の traQ ID の Unicode コードポイント昇順で返す。 |

`GET /api/authors?query=ali&limit=5` のレスポンス例です。表示名が同じ場合も `traqId` で区別できます。

```json
{
  "items": [
    {"traqId": "alice", "displayName": "Alice"},
    {"traqId": "alice2", "displayName": "Alice"}
  ]
}
```

## 補足

- 質問の開閉を問わず、質問を投稿した部員を検索対象にします。回答だけを投稿した部員は含めません。
- `query` の照合時は、大文字と小文字、ひらがなとカタカナ、全角と半角を区別せず、濁点・半濁点・小書き仮名・アクセントは区別します。途中の空白では分割せず、先頭の `@` などの記号も自動除去せずそのまま照合します。記号を含めても `400 Bad Request` にはなりません。
- 候補を選択した場合は、`traqId` を使って `GET /api/questions?author=alice`（[`GET /api/questions`](./questions-list.md)）のように完全一致で絞り込みます。
