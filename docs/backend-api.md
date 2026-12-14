# traP 知恵袋 バックエンド API

## ローカルで使う

リポジトリのルートから `mise run server` を実行します。MySQL が起動し、サーバーが DB スキーマを反映すると、API を `http://127.0.0.1:8080` で呼び出せます。[サーバーの起動手順](../server/README.md)

ローカルで API を直接呼び出すときは、すべての操作に `X-Forwarded-User` で traQ ID を渡します。traQ ID の形式であれば任意の ID を使えます。開発環境では `mock-admin` が管理者です。ブラウザーからは Vite の開発用プロキシを通して同じオリジンの `/api` を呼び出します。プロキシがヘッダーを付けます。[クライアントの起動手順](../client/README.md)

```bash
curl -H 'X-Forwarded-User: mock-alice' \
  http://127.0.0.1:8080/api/questions

curl -H 'X-Forwarded-User: mock-alice' -H 'Content-Type: application/json' \
  -d '{"title":"最初の質問","body":"Markdown で質問を書けます。"}' \
  http://127.0.0.1:8080/api/questions
```

表の入力欄に JSON の項目がある操作では、JSON のボディと `Content-Type: application/json` ヘッダーを送ります。レスポンスは JSON で、表に示すオブジェクトが最上位に入ります。詳細な型と制約は OpenAPI 定義で確認できます。[OpenAPI 定義](../openapi/openapi.yaml)

## エンドポイント

| メソッド | パス | 操作 | 入力 | 成功時の応答 |
| --- | --- | --- | --- | --- |
| `GET` | `/api/questions` | 質問一覧を取得する | クエリに `page`、`pageSize`、`sort`（任意） | `200` と質問一覧・ページ情報 |
| `POST` | `/api/questions` | 質問を投稿する | `title`、`body` | `201` と作成した質問 |
| `GET` | `/api/questions/{questionId}` | 質問詳細と回答を取得する | パスに質問 ID | `200` と質問詳細 |
| `PATCH` | `/api/questions/{questionId}` | 自分の質問を編集する | `title`、`body` のうち変更する項目 | `200` と保存した質問 |
| `PATCH` | `/api/questions/{questionId}/status` | 質問を閉じる、または再開する | `status` に `closed` または `open` | `200` と保存した質問 |
| `POST` | `/api/questions/{questionId}/interest` | 自分の「気になる」を付ける | パスに質問 ID | `200` と `{ id, interested, interestCount }` |
| `DELETE` | `/api/questions/{questionId}/interest` | 自分の「気になる」を外す | パスに質問 ID | `200` と `{ id, interested, interestCount }` |
| `GET` | `/api/questions/{questionId}/interested-members` | 「気になる」を付けている部員を取得する | パスに質問 ID | `200` と `{ items }` |
| `POST` | `/api/questions/{questionId}/answers` | 質問に回答を投稿する | `body` | `201` と作成した回答 |
| `PATCH` | `/api/answers/{answerId}` | 自分の回答を編集する | `body` | `200` と保存した回答 |
| `GET` | `/api/me` | 自分のプロフィールを取得する | — | `200` とプロフィール |
| `PATCH` | `/api/me` | 自分の表示名を変更する | `displayName` | `200` とプロフィール |

### エラー

エラーの詳細は JSON の `message`（文字列）に入ります。

| ステータス | 条件 |
| --- | --- |
| `400 Bad Request` | ID、ページ指定、JSON、または入力値が不正 |
| `401 Unauthorized` | 利用者を識別できない。`X-Forwarded-User` がない、または traQ ID の形式でない |
| `403 Forbidden` | 操作権限がない。他人の投稿の編集や、質問者・管理者以外による状態変更が該当する |
| `404 Not Found` | 指定された質問または回答が存在しない |
| `500 Internal Server Error` | サーバーで予期しない障害が発生した |

## API の挙動

### 一覧と詳細

- 質問一覧は開いている質問と閉じた質問を含みます。`sort` に指定できる値は `newest`（新着順）と `interest`（気になる順）です。未指定時は `newest` を使います。空文字、未対応の値、複数指定には `400` を返します。
- `sort=interest` の場合は「気になる」を付けている人数が多い順に並べてからページを分けます。同数の場合や `sort=newest` の場合は、作成日時が新しい順、同時刻なら質問 ID の降順です。`page` は 1 から数え、既定は 1 です。`pageSize` は 1〜100 件で、既定は 20 件です。
- 一覧のレスポンスには `items`、`page`、`pageSize`、`totalCount` が入ります。最終ページを超えた場合も `200` を返し、`items` は空の配列、ページ情報と総件数は通常どおり返します。
- 一覧の各項目は `id`、`title`、`status`、`author`、`createdAt`、`updatedAt`、`interested`、`interestCount` を含みます。作成・更新のレスポンスでは `body` が加わります。質問詳細ではさらに `answers` と `permissions` が加わります。
- 詳細の `answers` には回答を全件、作成日時が古い順、同時刻なら回答 ID の昇順で返します。回答がないときは空の配列です。回答の基本項目は `id`、`questionId`、`body`、`author`、`createdAt`、`updatedAt` です。詳細では各回答に `permissions` も入ります。

### 操作権限と質問の状態

- 編集できるのは投稿者本人です。質問を閉じる、または再開できるのは、質問者と管理者です。どちらも、誰が閉じた質問でも再開できます。質問詳細では、閲覧者の権限として質問に `permissions.canEdit` と `permissions.canChangeStatus`、各回答に `permissions.canEdit` を返します。サーバーは書き込み時にも権限を確認します。
- 新しい質問の初期状態は `open` です。閉じた質問も閲覧でき、新規回答や本人による編集ができます。権限のある利用者が現在と同じ状態を指定した場合も `200` を返します。
- 質問者も自分の質問に回答でき、同じ部員が同じ質問に複数回回答できます。質問・回答は、再送を含め、成功した `POST` ごとに新しく作成されます。

### 気になる

- `interested` は閲覧者自身が付けているか、`interestCount` は付けている部員の合計人数です。質問者も付け外しでき、質問が閉じていても操作できます。
- 付け外しのリクエストはボディなしで送ります。同じ操作を再送しても、「気になる」は部員ごとに一つまでで、`200` と操作後の状態・人数を返します。
- 「気になる」を付けている部員の一覧は、認証済みの部員なら誰でも取得できます。`items` には `traqId` と現在の `displayName` を traQ ID の昇順で全件返します。付けている部員がいない場合は空の配列です。

### プロフィールと投稿者

プロフィールと投稿の `author` には `displayName` と `traqId` が入ります。表示名の初期値は traQ ID です。本人が知恵袋で表示名を変更すると、過去の投稿にも現在の表示名が反映されます。表示名の重複は許可し、投稿者の識別や権限の照合には traQ ID の表記を使います。

### 入力とデータ形式

- 入力上限はタイトルが 120 文字、本文が 20,000 文字、表示名が 32 文字です。文字数は Unicode コードポイントで数えます。空文字列と Unicode の空白文字だけで構成された値は `400` になります。本文は Markdown 文字列として扱い、改行と空白をそのまま保存します。
- `PATCH` は指定した項目だけを更新し、同じ項目を続けて更新した場合は、サーバーが後から保存した値を採用します。空のオブジェクト、`null`、仕様にない項目を含む書き込み要求は `400` になります。
- 質問・回答の ID は、正の 32 ビット整数（1〜2,147,483,647）です。レスポンスでは JSON 数値として返します。
- 日時はマイクロ秒精度の UTC の RFC 3339 形式です。投稿時の `createdAt` と `updatedAt` は同じで、本文・タイトル・状態が実際に変わったときに `updatedAt` を更新します。

## 認証の運用

- サーバーは `X-Forwarded-User` の traQ ID をそのまま部員として扱います。ヘッダーがない、または traQ ID の形式でないリクエストは、画面のファイルを含めて `401` になります。管理者は `QA_ADMIN_USERS` に traQ ID をカンマ区切りで指定します。開発環境の既定は `mock-admin` です。[サーバー設定](../server/README.md#環境変数) · [認証ミドルウェア](../server/handler/auth.go)
- Vite の開発用プロキシは `/api` をバックエンドに転送し、`X-Forwarded-User` を `QA_DEV_TRAQ_ID` で指定した ID（既定は `mock-alice`）に上書きします。転送先は `QA_DEV_API_TARGET` で指定します。設定を変更したら Vite を再起動します。[クライアント設定](../client/README.md#開発) · [Vite のプロキシ設定](https://vite.dev/config/server-options#server-proxy)
- 本番は NeoShowcase の traQ 認証をログイン必須にして公開し、ログイン済みの利用者を部員とみなします。サーバーはヘッダーの値を検証しないため、アプリには、利用者が付けた `X-Forwarded-User` をログイン済みの ID で上書きするプロキシを通してだけ届くようにします。

## 保存と最小版の範囲

質問・回答・「気になる」のスキーマは `server/schema/schema.sql` で管理し（[DB スキーマの変更](migration.md)）、サーバーの再起動後も既存データを読み返せます。質問と回答の ID は MySQL の `INT` で連番を採番します。この範囲の整数は JavaScript で正確に扱えます。[MySQL の整数型](https://dev.mysql.com/doc/refman/8.4/en/integer-types.html) · [JavaScript の安全な整数](https://developer.mozilla.org/ja/docs/Web/JavaScript/Reference/Global_Objects/Number/MAX_SAFE_INTEGER)

最小版の完成条件は、開発環境でエンドポイント表の操作が動き、再起動後に質問と回答を読み返せることです。質問の取り下げと投稿の削除は最小版の範囲外です。回答が増えた段階で、質問詳細の回答のページ分割を再検討します。

## traQ の識別子

traQ ID は入会時に設定する固有かつ固定のアカウント名で、traQ API の `User.name` に当たります。`User.id` は traQ のユーザー UUID、`User.displayName` は本人が変更できる traQ 上の表示名です。[traP 入会の手引き](https://trap.jp/post/2835/#注意事項) · [traQ API の User スキーマ](https://github.com/traPtitech/traQ/blob/master/docs/v3-api.yaml#L5341-L5358) · [ユーザー登録時の重複エラー](https://github.com/traPtitech/traQ/blob/master/docs/v3-api.yaml#L1983-L2018) · [本人によるプロフィール変更のスキーマ](https://github.com/traPtitech/traQ/blob/master/docs/v3-api.yaml#L6049-L6072)

traQ の OIDC UserInfo では、`sub` がユーザー UUID、`preferred_username` が traQ ID、`traq.display_name` が traQ 上の表示名に対応します。[traQ API の OIDCUserInfo スキーマ](https://github.com/traPtitech/traQ/blob/master/docs/v3-api.yaml#L5749-L5813)

## 部内サービスの認証事例

- 春ハッカソンの shaQ は NeoShowcase の認証を採用しました。1-Monthon の leaQ は、ユーザー名のヘッダーを付加する開発用プロキシで、公開環境からのリクエストをローカルで再現しました。部内アンケートの anke-to も認証済み ID の受け渡しに `X-Forwarded-User` を使います。[shaQ の開発記事](https://trap.jp/post/2985/#hachimitsu) · [leaQ の認証設計](https://trap.jp/post/2363/#認証) · [anke-to の開発手順](https://github.com/traPtitech/anke-to#サーバーサイド)
- rucQ はローカルで traQ も起動し、`.env` の `RUCQ_USER` で利用者を切り替えます。[rucQ の開発手順](https://github.com/traPtitech/rucQ#開発環境の立ち上げ)
