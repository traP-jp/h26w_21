# `POST /api/questions/{questionId}/close`

質問者本人が自分の質問を閉じます。

## パスパラメータ

| 項目 | 内容 |
| --- | --- |
| `questionId` | 質問 ID（1 以上 2,147,483,647 以下の整数） |

## レスポンス

成功時は `200 OK` で `ClosedQuestion`（[`Question`](./response-types.md#question) に操作後の `permissions` を加えたオブジェクト）を返します。

| 項目 | 内容 |
| --- | --- |
| `status` | 常に `closed` |
| `closedAt` | クローズ日時（常に非 `null`） |
| `permissions` | 操作後の質問者の権限。常に `{"isAuthor": true, "canClose": false}` |

```json
{
  "id": 42,
  "title": "Vue の型定義について",
  "body": "型を共有する方法を教えてください。",
  "status": "closed",
  "category": "programming",
  "tags": ["Vue", "TypeScript"],
  "answerCount": 1,
  "author": {"traqId": "alice", "displayName": "Alice"},
  "createdAt": "2026-12-15T01:00:00.000000Z",
  "updatedAt": "2026-12-15T02:00:00.000000Z",
  "lastActivityAt": "2026-12-15T01:10:00.000000Z",
  "closedAt": "2026-12-15T02:00:00.000000Z",
  "interested": false,
  "interestCount": 1,
  "interestedMembers": [
    {"traqId": "bob", "displayName": "Bob"}
  ],
  "unreadCount": 0,
  "stamps": [],
  "permissions": {"isAuthor": true, "canClose": false}
}
```

## 補足

- リクエストボディなしで送ります。
- 手動で閉じられるのは質問者本人だけです。本人以外は管理者でも `403 Forbidden` を返します。
- 自動クローズとの競合や再送で既に閉じている場合も、質問者本人には `updatedAt`・`lastActivityAt`・`closedAt` を維持したまま `200 OK` で `ClosedQuestion` を返します。
- `open` から `closed` に変わったときは、手動・自動とも質問の `updatedAt` と `closedAt` を同じ時刻に更新し、`lastActivityAt` は維持します。
- 画面は取得済みの `answers` を保持したまま質問本体と権限を更新できるため、質問詳細を再取得せずに「質問を閉じる」操作を非表示にできます。
- サーバーは別途、期限に達した質問を自動で閉じます（未実装）。手動・自動とも `open` から `closed` への一方向であり、再開できません。再質問するときは元の質問を本文で引用し、新しい質問を投稿します。
- クローズ後も回答の投稿、質問・回答・タグの編集、リアクションができます。
- `questionId` の形式が不正な場合は `400 Bad Request`、質問が存在しない場合は `404 Not Found` を返します。
