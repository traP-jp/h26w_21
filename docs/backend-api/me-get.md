# `GET /api/me`

自分のプロフィールを取得します。

## レスポンス

成功時は `200 OK` で [`MemberProfile`](./response-types.md#memberprofile) を返します。

## 補足

- 表示名を設定するまでの初期値は traQ ID です。
- 表示名の変更は [`PATCH /api/me`](./me-update.md) で行います。
