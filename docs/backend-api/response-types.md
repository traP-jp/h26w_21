# 共通レスポンス型

複数のエンドポイントで共有されるレスポンス型をまとめています。

## `MemberProfile`

部員のプロフィールや投稿者情報を表します。`GET /api/me`、`PATCH /api/me` のレスポンスや、`AuthorList`、`Question`、`QuestionReactions`、`Answer`、`StampReactionMember` の要素として使われます。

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

質問本体を表します。`GET /api/questions` や `GET /api/me/interests` の各要素、`POST /api/questions`、`PATCH /api/questions/{questionId}`、`PUT /api/questions/{questionId}/tags` のレスポンスで使われ、`QuestionDetail` や `ClosedQuestion` のベースになります。

| 項目 | 内容 |
| --- | --- |
| `id` | 質問 ID（1 以上 2,147,483,647 以下の整数） |
| `title` | 質問のタイトル |
| `body` | 質問の Markdown 本文 |
| `status` | 質問の開閉状態（`open` または `closed`） |
| `category` | 質問のカテゴリ ID |
| `tags` | 質問に付いているタグ名の配列（指定順を保持） |
| `answerCount` | この質問への回答の総数。0 件なら未回答 |
| `author` | 質問者の [`MemberProfile`](#memberprofile) |
| `createdAt` | 作成日時 |
| `updatedAt` | 最終更新日時 |
| `lastActivityAt` | 最終活動日時 |
| `closedAt` | クローズ日時。未クローズ（`status` が `open`）の間は `null` |
| `interested` | 閲覧者自身が「気になる」を付けているか |
| `interestCount` | 「気になる」を付けている部員の人数 |
| `interestedMembers` | 「気になる」を付けている部員の一覧（[`MemberProfile`](#memberprofile) の配列）。該当なしなら `[]` |
| `unreadCount` | 閲覧者自身の未読回答数。「気になる」を付けていない場合は常に `0` |
| `stamps` | 質問に付いているスタンプの配列（[`StampReaction`](#stampreaction)）。該当なしなら `[]` |

```json
{
  "id": 42,
  "title": "Vue の型定義について",
  "body": "型を共有する方法を教えてください。",
  "status": "open",
  "category": "programming",
  "tags": ["Vue", "TypeScript"],
  "answerCount": 0,
  "author": {"traqId": "alice", "displayName": "Alice"},
  "createdAt": "2026-12-15T01:00:00.000000Z",
  "updatedAt": "2026-12-15T01:00:00.000000Z",
  "lastActivityAt": "2026-12-15T01:00:00.000000Z",
  "closedAt": null,
  "interested": true,
  "interestCount": 1,
  "interestedMembers": [
    {"traqId": "alice", "displayName": "Alice"}
  ],
  "unreadCount": 0,
  "stamps": []
}
```

`updatedAt`、`lastActivityAt`、`closedAt` の更新規則は [質問の日時更新規則](../backend-api.md#質問の日時更新規則)、`interestedMembers`・`unreadCount`・`stamps` の集計と並び順の規則は [`QuestionReactions`](#questionreactions) を参照してください。

## `QuestionReactions`

質問へのリアクション状態を表します。質問への「気になる」、既読化、およびスタンプの付与・取り消し API のレスポンスで使われます。

| 項目 | 内容 |
| --- | --- |
| `interested` | 閲覧者自身が「気になる」を付けているか |
| `interestCount` | 「気になる」を付けている部員の人数 |
| `interestedMembers` | 「気になる」を付けている部員の一覧（[`MemberProfile`](#memberprofile) の配列）。該当なしなら `[]` |
| `unreadCount` | 閲覧者自身の未読回答数。「気になる」を付けていない場合は常に `0` |
| `stamps` | 質問に付いているスタンプの一覧（[`StampReaction`](#stampreaction) の配列）。該当なしなら `[]` |

```json
{
  "interested": true,
  "interestCount": 2,
  "interestedMembers": [
    {"traqId": "alice", "displayName": "Alice"},
    {"traqId": "bob", "displayName": "Bob"}
  ],
  "unreadCount": 0,
  "stamps": [
    {
      "stampId": "56bc4c03-1650-4c1a-8db3-879cf11c14be",
      "count": 3,
      "stamped": true,
      "members": [
        {"member": {"traqId": "alice", "displayName": "Alice"}, "count": 2},
        {"member": {"traqId": "bob", "displayName": "Bob"}, "count": 1}
      ]
    }
  ]
}
```

### `interestedMembers` の並び順と重複の規則

- 同じ部員は重複させず、1 部員につき 1 要素へまとめます。要素数は `interestCount` と一致します。
- 各部員が「気になる」を付けた日時の昇順、同時刻なら `traqId` の Unicode コードポイント昇順で並べます。
- 「気になる」を取り消した後に付け直すと、付け直した時点を新しい日時として末尾に並びます。

### `unreadCount` の集計規則

- 「気になる」を付けた時点以降に他者が新しく投稿した回答のうち、未読の件数を返します。
- 自分自身が投稿した回答、および既存回答の編集はカウントしません。
- 「気になる」を付けていない質問では常に `0` を返します。
- 他者の未読数は公開せず、常に閲覧者自身の値のみを返します。

### `stamps` の集計と並び順の規則

- 1 回以上付いているスタンプを `stampId` ごとに 1 要素へまとめ、その投稿で合計回数が 0 から 1 以上になった直近の日時の昇順、同時刻なら `stampId` の昇順で返します。
- 最初に付けた人が取り消しても、1 回以上残っている間は表示順を維持します。
- 全員が取り消した後に付け直すと、その時点が新しい基準日時になり末尾に並びます。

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
      "count": 3,
      "stamped": true,
      "members": [
        {"member": {"traqId": "alice", "displayName": "Alice"}, "count": 2},
        {"member": {"traqId": "bob", "displayName": "Bob"}, "count": 1}
      ]
    },
    {
      "stampId": "c502c794-b5d3-4816-a5a1-1584a32c2102",
      "count": 1,
      "stamped": true,
      "members": [
        {"member": {"traqId": "alice", "displayName": "Alice"}, "count": 1}
      ]
    }
  ]
}
```

`stamps` の集計と並び順の規則は [`QuestionReactions`](#questionreactions) と同じです。

## `StampReaction`

質問または回答に付いたスタンプ 1 種類分の集計を表します。`Question.stamps`、`QuestionReactions.stamps`、`AnswerReactions.stamps` の各要素として使われます。

| 項目 | 内容 |
| --- | --- |
| `stampId` | traQ のスタンプ ID（小文字の UUID） |
| `count` | そのスタンプが付けられた合計回数（1 以上） |
| `stamped` | 閲覧者自身がそのスタンプを 1 回以上付けているか |
| `members` | そのスタンプを付けた部員と回数の一覧（[`StampReactionMember`](#stampreactionmember) の配列、1 件以上） |

### `members` の並び順と重複の規則

- 同じ部員は重複させず、1 部員につき 1 要素へまとめます。各要素の `count` の合計は `StampReaction.count` と一致します。
- 各部員が最初に付けた日時の昇順、同時刻なら `traqId` の Unicode コードポイント昇順で並べます。
- 自分のスタンプを取り消した後に付け直すと、その時点を最初に付けた日時として扱います。

## `StampReactionMember`

特定のスタンプを付けた部員 1 人分のプロフィールと回数を表します。`StampReaction.members` の各要素として使われます。

| 項目 | 内容 |
| --- | --- |
| `member` | スタンプを付けた部員の [`MemberProfile`](#memberprofile) |
| `count` | その部員がそのスタンプを付けた回数（1 以上） |

```json
{
  "member": {"traqId": "alice", "displayName": "Alice"},
  "count": 2
}
```

## `FileMeta`

アップロードされたファイルのメタデータを表します。`POST /api/files`、`GET /api/files/{fileId}/meta` のレスポンスで使われます。

| 項目 | 内容 |
| --- | --- |
| `id` | ファイル ID（ハイフン付き 36 文字の小文字 UUID） |
| `name` | ファイル名（制御文字とパス区切りを除いた 1〜255 文字の UTF-8 文字列） |
| `mime` | 判定された MIME タイプ |
| `size` | ファイルサイズ（1 バイト以上 30 MiB 以下のバイト数） |
| `uploader` | アップロードした部員の [`MemberProfile`](#memberprofile) |
| `createdAt` | アップロード日時 |
| `permissions` | 閲覧者の操作権限（[`FilePermissions`](#filepermissions)） |

```json
{
  "id": "56bc4c03-1650-4c1a-8db3-879cf11c14be",
  "name": "screenshot.png",
  "mime": "image/png",
  "size": 12345,
  "uploader": {"traqId": "alice", "displayName": "Alice"},
  "createdAt": "2026-12-19T03:00:00.000000Z",
  "permissions": {"canDelete": true}
}
```

## `FilePermissions`

閲覧者がファイルに対して行える操作を表します。`FileMeta.permissions` で使われます。

| 項目 | 内容 |
| --- | --- |
| `canDelete` | 閲覧者がこのファイルをアップロードした本人なら `true` |
