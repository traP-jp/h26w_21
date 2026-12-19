# `GET /api/members/{traqId}`

指定した部員のプロフィールを取得します。

## パスパラメータ

| パラメータ | 内容 |
| --- | --- |
| `traqId` | 対象部員の traQ ID（先頭の `@` を除く）。半角英数字・`_`・`-` からなる 1 文字以上 32 文字以下の文字列。大文字と小文字を区別する。形式が不正なら `400 Bad Request` になる。 |

## レスポンス

成功時は `200 OK` で [`MemberProfileDetail`](./response-types.md#memberprofiledetail) を返します。

## 補足

- traQ 上に実在するアカウントかの確認は行いません。プロフィール未設定の部員を含め、`traqId` の形式が正しければ `displayName` に指定された `traqId`、`bio` に空文字列を入れて `200 OK` を返します。
- 自分自身の `traqId` を指定した場合は [`GET /api/me`](./me-get.md) と同じ内容を返します。
