# `GET /api/me`

自分のプロフィールを取得します。

## レスポンス

成功時は `200 OK` で [`MemberProfileDetail`](./response-types.md#memberprofiledetail) を返します。

## 補足

- 表示名を設定するまでの初期値は traQ ID、`bio` の初期値は空文字列です。
- 表示名と `bio` の変更は [`PATCH /api/me`](./me-update.md) で行います。
- 認証ヘッダーの traQ ID が traQ 上に実在するアカウントかの確認は行いません。
