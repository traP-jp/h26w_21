# `GET /api/me/interests`

閲覧者自身が「気になる」を付けている質問の一覧をページ単位で取得します。

## クエリパラメータ

パラメータはすべて任意です。同じパラメータの複数指定、空文字、不正な値は `400 Bad Request` になります。

| パラメータ | 既定値 | 内容 |
| --- | --- | --- |
| `page` | `1` | 1 以上の整数 |
| `pageSize` | `20` | 1 以上 100 以下の整数 |

## レスポンス

成功時は `200 OK` で `InterestedQuestionPage` を返します。該当なし、または最終ページを超えた場合も `200 OK` で空の `items` とページ情報・集計値を返します。

| 項目 | 内容 |
| --- | --- |
| `items` | [`Question`](./response-types.md#question) の配列 |
| `page` | 現在のページ番号 |
| `pageSize` | 1 ページの件数 |
| `total` | 閲覧者自身が「気になる」を付けている質問の総数。ページ分割前に集計する。 |
| `totalUnreadCount` | 閲覧者自身が「気になる」を付けているすべての質問における `unreadCount` の合計。ページをまたいで集計する。 |

```json
{
  "items": [
    {
      "id": 42,
      "title": "Vue の型定義について",
      "body": "型を共有する方法を教えてください。",
      "status": "open",
      "category": "programming",
      "tags": ["Vue", "TypeScript"],
      "answerCount": 2,
      "author": {"traqId": "alice", "displayName": "Alice"},
      "createdAt": "2026-12-15T01:00:00.000000Z",
      "updatedAt": "2026-12-15T01:00:00.000000Z",
      "lastActivityAt": "2026-12-15T01:20:00.000000Z",
      "closedAt": null,
      "interested": true,
      "interestCount": 2,
      "interestedMembers": [
        {"traqId": "alice", "displayName": "Alice"},
        {"traqId": "bob", "displayName": "Bob"}
      ],
      "unreadCount": 1,
      "stamps": []
    }
  ],
  "page": 1,
  "pageSize": 20,
  "total": 1,
  "totalUnreadCount": 1
}
```

## 補足

- 未読回答がある質問（`unreadCount` が 1 以上）を先頭、未読回答がない質問（`unreadCount` が 0）を後ろに並べてからページを分けます。
- 同じグループ内は `lastActivityAt` の降順、同順位なら `createdAt` の降順、さらに同時刻なら質問 ID の降順で返します。
- `totalUnreadCount` には閲覧者自身の未読回答数のみを集計し、他者の未読状態は含めません。
