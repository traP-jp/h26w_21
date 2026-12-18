# 共通レスポンス型

複数のエンドポイントで共有されるレスポンス型をまとめています。

## `MemberProfile`

投稿者や質問者候補の情報を表します。`AuthorList`、`Question`、`Answer` の要素として使われます。

| 項目 | 内容 |
| --- | --- |
| `traqId` | 部員の traQ ID（先頭の `@` を除く） |
| `displayName` | 知恵袋上の現在の表示名。未設定の初期値は traQ ID |

```json
{
  "traqId": "alice",
  "displayName": "Alice"
}
```

## `MemberProfileDetail`

自己紹介を含む部員のプロフィール詳細を表します。`GET /api/me`、`PATCH /api/me`、`GET /api/members/{traqId}` のレスポンスとして使われます。

| 項目 | 内容 |
| --- | --- |
| `traqId` | 部員の traQ ID（先頭の `@` を除く） |
| `displayName` | 知恵袋上の現在の表示名。未設定の初期値は traQ ID |
| `bio` | 部員の自己紹介（Markdown 文字列）。未設定の初期値は空文字列 |

```json
{
  "traqId": "alice",
  "displayName": "Alice",
  "bio": "SysAd 班です。"
}
```

## `Question`

質問本体を表します。`POST /api/questions`、`PATCH /api/questions/{questionId}`、`PUT /api/questions/{questionId}/tags` のレスポンスで使われ、`QuestionDetail` や `ClosedQuestion` のベースになります。

| 項目 | 内容 |
| --- | --- |
| `id` | 質問 ID（1 以上 2,147,483,647 以下の整数） |
| `title` | 質問のタイトル |
| `body` | 質問の Markdown 本文 |
| `status` | 質問の開閉状態（`open` または `closed`） |
| `category` | 質問のカテゴリ名 |
| `tags` | 質問に付いているタグ名の配列（指定順を保持） |
| `answerCount` | この質問への回答の総数。0 件なら未回答 |
| `author` | 質問者の [`MemberProfile`](#memberprofile) |
| `createdAt` | 作成日時 |
| `updatedAt` | 最終更新日時 |
| `lastActivityAt` | 最終活動日時 |
| `interested` | 閲覧者自身が「気になる」を付けているか |
| `interestCount` | 「気になる」を付けている部員の人数 |
| `stamps` | 質問に付いているスタンプの配列（[`StampReaction`](#stampreaction)）。該当なしなら `[]` |

```json
{
  "id": 42,
  "title": "Vue の型定義について",
  "body": "型を共有する方法を教えてください。",
  "status": "open",
  "category": "SysAd",
  "tags": ["Vue", "TypeScript"],
  "answerCount": 0,
  "author": {"traqId": "alice", "displayName": "Alice"},
  "createdAt": "2026-12-15T01:00:00.000000Z",
  "updatedAt": "2026-12-15T01:00:00.000000Z",
  "lastActivityAt": "2026-12-15T01:00:00.000000Z",
  "interested": false,
  "interestCount": 0,
  "stamps": []
}
```

質問一覧（`GET /api/questions`）の各要素である `QuestionListItem` は、`Question` から `body` と `stamps` を除いた構成です。`updatedAt` と `lastActivityAt` の更新規則は [質問の日時更新規則](../backend-api.md#質問の日時更新規則) を参照してください。

## `QuestionReactions`

質問へのリアクション状態を表します。質問への「気になる」およびスタンプの付与・取り消し API のレスポンスで使われます。

| 項目 | 内容 |
| --- | --- |
| `interested` | 閲覧者自身が「気になる」を付けているか |
| `interestCount` | 「気になる」を付けている部員の人数 |
| `stamps` | 質問に付いているスタンプの一覧（[`StampReaction`](#stampreaction) の配列）。該当なしなら `[]` |

```json
{
  "interested": true,
  "interestCount": 3,
  "stamps": [
    {
      "stampId": "56bc4c03-1650-4c1a-8db3-879cf11c14be",
      "count": 2,
      "stamped": true,
      "createdAt": "2026-12-15T01:05:00.000000Z"
    }
  ]
}
```

## `Answer`

回答本体を表します。`POST /api/questions/{questionId}/answers`、`PATCH /api/answers/{answerId}` のレスポンスで使われ、`AnswerDetail` のベースになります。

| 項目 | 内容 |
| --- | --- |
| `id` | 回答 ID（1 以上 2,147,483,647 以下の整数） |
| `questionId` | 回答先の質問 ID |
| `body` | 回答の Markdown 本文 |
| `author` | 回答者の [`MemberProfile`](#memberprofile) |
| `createdAt` | 作成日時 |
| `updatedAt` | 最終更新日時 |
| `reactions` | 回答へのリアクション（[`AnswerReactions`](#answerreactions)） |

```json
{
  "id": 101,
  "questionId": 42,
  "body": "openapi-typescript で生成できます。",
  "author": {"traqId": "bob", "displayName": "Bob"},
  "createdAt": "2026-12-15T01:10:00.000000Z",
  "updatedAt": "2026-12-15T01:10:00.000000Z",
  "reactions": {"hearted": false, "stamps": []}
}
```

## `AnswerReactions`

回答へのリアクション状態を表します。回答へのハートやスタンプの付与・取り消し API のレスポンスと、`Answer.reactions` で使われます。

| 項目 | 内容 |
| --- | --- |
| `hearted` | 現在、質問者のハートが付いているか |
| `stamps` | 回答に付いているスタンプの一覧（[`StampReaction`](#stampreaction) の配列）。該当なしなら `[]` |

```json
{
  "hearted": true,
  "stamps": [
    {
      "stampId": "56bc4c03-1650-4c1a-8db3-879cf11c14be",
      "count": 2,
      "stamped": true,
      "createdAt": "2026-12-15T01:05:00.000000Z"
    },
    {
      "stampId": "c502c794-b5d3-4816-a5a1-1584a32c2102",
      "count": 1,
      "stamped": true,
      "createdAt": "2026-12-15T01:06:00.000000Z"
    }
  ]
}
```

## `StampReaction`

質問または回答に付いたスタンプ 1 種類分の集計を表します。`Question.stamps`、`QuestionReactions.stamps`、`AnswerReactions.stamps` の各要素として使われます。

| 項目 | 内容 |
| --- | --- |
| `stampId` | traQ のスタンプ ID（小文字の UUID） |
| `count` | そのスタンプを付けている部員の人数（1 以上） |
| `stamped` | 閲覧者自身がそのスタンプを付けているか |
| `createdAt` | その投稿でスタンプの人数が 0 から 1 になった直近の日時 |

### 集計と並び順の規則

- 1 人以上が付けているスタンプを `stampId` ごとに 1 要素へまとめ、`createdAt` の昇順、同時刻なら `stampId` の昇順で返します。
- 最初に付けた人が取り消しても、1 人以上残っている間は `createdAt` と表示順を維持します。
- 全員が取り消した後に付け直すと、その時点が新しい `createdAt` になります。
