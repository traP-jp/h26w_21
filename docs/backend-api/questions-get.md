# `GET /api/questions/{questionId}`

指定した質問の詳細、回答一覧、および閲覧者の操作権限を取得します。

## パスパラメータ

| 項目 | 内容 |
| --- | --- |
| `questionId` | 質問 ID（1 以上 2,147,483,647 以下の整数） |

## レスポンス

成功時は `200 OK` で `QuestionDetail`（[`Question`](./response-types.md#question) に次の項目を加えたオブジェクト）を返します。

| 追加項目 | 内容 |
| --- | --- |
| `permissions` | 質問に対する閲覧者の操作権限（`isAuthor` と `canClose` を持つ `QuestionPermissions`） |
| `answers` | 回答の配列（`AnswerDetail`）。各要素は [`Answer`](./response-types.md#answer) にその回答の `permissions`（`isAuthor` を持つ `AnswerPermissions`）を加えたもの。回答がない場合は `[]` |

```json
{
  "id": 42,
  "title": "Vue の型定義について",
  "body": "型を共有する方法を教えてください。",
  "status": "open",
  "category": "programming",
  "tags": ["Vue", "TypeScript"],
  "answerCount": 1,
  "author": {"traqId": "alice", "displayName": "Alice"},
  "createdAt": "2026-12-15T01:00:00.000000Z",
  "updatedAt": "2026-12-15T01:00:00.000000Z",
  "lastActivityAt": "2026-12-15T01:10:00.000000Z",
  "closedAt": null,
  "interested": false,
  "interestCount": 1,
  "interestedMembers": [
    {"traqId": "bob", "displayName": "Bob"}
  ],
  "unreadCount": 0,
  "stamps": [],
  "permissions": {"isAuthor": true, "canClose": true},
  "answers": [
    {
      "id": 101,
      "questionId": 42,
      "body": "openapi-typescript で生成できます。",
      "author": {"traqId": "bob", "displayName": "Bob"},
      "createdAt": "2026-12-15T01:10:00.000000Z",
      "updatedAt": "2026-12-15T01:10:00.000000Z",
      "reactions": {"hearted": false, "stamps": []},
      "permissions": {"isAuthor": false}
    }
  ]
}
```

## 操作権限の判定

画面では次の 4 区分で操作を表示します。全部員が行える操作には個別のフラグを設けません。サーバーは各操作の実行時に権限を検査します。

| 操作できる部員 | 判定に使う項目 | 操作 |
| --- | --- | --- |
| 質問者本人 | `permissions.isAuthor` | 質問のタイトル・本文・カテゴリの編集、自己回答を含む各回答へのハートの付与・取り消し |
| その回答の投稿者本人 | `answers[].permissions.isAuthor` | その回答の本文の編集 |
| 質問者本人かつ質問が `open` | `permissions.canClose` | 質問のクローズ |
| 全部員 | 判定不要 | 回答の投稿、タグの編集、「気になる」・スタンプの付与と取り消し |

例えば、質問者が他の部員の回答を見る場合、質問の `permissions.isAuthor` は `true`、その回答の `permissions.isAuthor` は `false` です。ハートを付けられますが、回答本文は編集できません。質問をクローズすると質問者の `permissions.canClose` だけが `false` に変わります。

## 補足

- `answers` はクローズ後に投稿された回答も含め、作成日時、回答 ID の順に昇順で全件を返します。
- この操作だけでは既読状態は更新されません。既読にするには [`POST /api/questions/{questionId}/read`](./questions-read.md) を呼び出します。
- `questionId` の形式が不正な場合は `400 Bad Request`、質問が存在しない場合は `404 Not Found` を返します。
