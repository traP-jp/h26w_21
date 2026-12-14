# traP 知恵袋 バックエンド API

フロントエンドから呼び出す `/api` エンドポイントの仕様です。詳細な型定義と制約は [OpenAPI 定義](../openapi/openapi.yaml) を参照してください。

## エンドポイント一覧

| メソッド | パス | 概要 | 成功時 |
| --- | --- | --- | --- |
| `GET` | [`/api/questions`](#get-apiquestions) | 質問一覧を取得する | `200` |
| `POST` | [`/api/questions`](#post-apiquestions) | 質問を投稿する | `201` |
| `GET` | [`/api/questions/{questionId}`](#get-apiquestionsquestionid) | 質問詳細と回答を取得する | `200` |
| `PATCH` | [`/api/questions/{questionId}`](#patch-apiquestionsquestionid) | 自分の質問を編集する | `200` |
| `PATCH` | [`/api/questions/{questionId}/status`](#patch-apiquestionsquestionidstatus) | 質問を閉じる、または再開する | `200` |
| `POST` | [`/api/questions/{questionId}/interest`](#post-apiquestionsquestionidinterest) | 自分の「気になる」を付ける | `200` |
| `DELETE` | [`/api/questions/{questionId}/interest`](#delete-apiquestionsquestionidinterest) | 自分の「気になる」を外す | `200` |
| `GET` | [`/api/questions/{questionId}/interested-members`](#get-apiquestionsquestionidinterested-members) | 「気になる」を付けている部員を取得する | `200` |
| `POST` | [`/api/questions/{questionId}/answers`](#post-apiquestionsquestionidanswers) | 質問に回答を投稿する | `201` |
| `PATCH` | [`/api/answers/{answerId}`](#patch-apianswersanswerid) | 自分の回答を編集する | `200` |
| `GET` | [`/api/me`](#get-apime) | 自分のプロフィールを取得する | `200` |
| `PATCH` | [`/api/me`](#patch-apime) | 自分の表示名を変更する | `200` |

## API リファレンス

### `GET /api/questions`

質問一覧をページ単位で取得します。開いている質問と閉じた質問の両方を含みます。

#### クエリパラメータ

| 項目 | 必須 | 既定値 | 制約 |
| --- | --- | --- | --- |
| `category` | 任意 | `all` | [カテゴリ名](#データ形式)を 1 つ指定して絞り込む。`all` はすべての質問を対象にする。空文字、未対応の値、複数指定は `400 Bad Request`。 |
| `page` | 任意 | `1` | 1 以上の整数。空文字、未対応の値、複数指定は `400 Bad Request`。 |
| `pageSize` | 任意 | `20` | 1 以上 100 以下の整数。空文字、未対応の値、複数指定は `400 Bad Request`。 |
| `sort` | 任意 | `newest` | `newest` は新着順、`interest` は気になる順。空文字、未対応の値、複数指定は `400 Bad Request`。 |

#### レスポンス

成功時は `200 OK` で次の項目を返します。

| 項目 | 内容 |
| --- | --- |
| `items` | 質問の配列。各要素は `id`、`title`、`status`、`category`、`author`、`createdAt`、`updatedAt`、`interested`、`interestCount` を含む。 |
| `page` | ページ番号 |
| `pageSize` | 1 ページの件数 |
| `total` | 絞り込み後、ページ分割前の質問の総件数 |

#### 補足

- `sort=interest` の場合は「気になる」を付けている人数が多い順に並べてからページを分けます。
- `sort=interest` で同数の場合や `sort=newest` の場合は、作成日時が新しい順、同時刻なら質問 ID の降順です。
- 最終ページを超えた場合も `200 OK` を返し、`items` は空配列になります。ページ情報と総件数は通常どおり返します。

### `POST /api/questions`

新しい質問を投稿します。初期状態は `open` です。

#### リクエストボディ

| 項目 | 必須 | 内容 |
| --- | --- | --- |
| `title` | 必須 | タイトル。1 文字以上 120 文字以下で、空白のみ不可。 |
| `body` | 必須 | 本文。1 文字以上 20,000 文字以下の Markdown 文字列で、空白のみ不可。 |
| `category` | 必須 | [カテゴリ名](#データ形式)を 1 つ指定 |

#### レスポンス

成功時は `201 Created` で作成した質問を返します。含まれる項目は `id`、`title`、`body`、`status`、`category`、`author`、`createdAt`、`updatedAt`、`interested`、`interestCount` です。

#### 補足

- 再送を含め、成功した `POST` ごとに新しい質問を作成します。
- 投稿時の `createdAt` と `updatedAt` は同じです。
- 本文は改行と空白をそのまま保存します。

### `GET /api/questions/{questionId}`

質問の詳細と回答一覧、閲覧者の操作権限を取得します。閉じた質問も閲覧できます。

#### パスパラメータ

| 項目 | 内容 |
| --- | --- |
| `questionId` | 質問 ID |

#### レスポンス

成功時は `200 OK` で次の項目を返します。

| 項目 | 内容 |
| --- | --- |
| `id`、`title`、`body`、`status`、`category`、`author`、`createdAt`、`updatedAt`、`interested`、`interestCount` | 質問本体の各項目 |
| `permissions` | 閲覧者の操作権限。`canEdit` は質問者本人の場合に `true` になる。`canChangeStatus` は管理者の場合、または質問者本人が開いている質問を閲覧している場合に `true` になる。 |
| `answers` | 回答の全件配列。各要素は `id`、`questionId`、`body`、`author`、`createdAt`、`updatedAt`、`permissions` を含む。各回答の `permissions` は回答者本人かどうかを表す `canEdit` を持つ。 |

#### 補足

- `answers` は作成日時が古い順、同時刻なら回答 ID の昇順で返します。回答がないときは空配列です。
- 質問が存在しない場合は `404 Not Found` を返します。

### `PATCH /api/questions/{questionId}`

自分の質問のタイトル、本文、カテゴリを編集します。閉じた質問も本人が編集できます。実行できるのは投稿者本人のみです。

#### パスパラメータ

| 項目 | 内容 |
| --- | --- |
| `questionId` | 質問 ID |

#### リクエストボディ

変更する項目を 1 つ以上指定します。

| 項目 | 必須 | 内容 |
| --- | --- | --- |
| `title` | 任意 | タイトル。1 文字以上 120 文字以下で、空白のみ不可。 |
| `body` | 任意 | 本文。1 文字以上 20,000 文字以下の Markdown 文字列で、空白のみ不可。 |
| `category` | 任意 | [カテゴリ名](#データ形式)を 1 つ指定 |

#### レスポンス

成功時は `200 OK` で保存した質問を返します。含まれる項目は `id`、`title`、`body`、`status`、`category`、`author`、`createdAt`、`updatedAt`、`interested`、`interestCount` です。

#### 補足

- 指定した項目だけを更新します。同じ項目を続けて更新した場合は、サーバーが後から保存した値を採用します。
- タイトル、本文、カテゴリのいずれかが実際に変わったときに `updatedAt` を更新します。
- 他人の質問を編集しようとした場合は `403 Forbidden` を返します。質問が存在しない場合は `404 Not Found` を返します。

### `PATCH /api/questions/{questionId}/status`

質問者と管理者は質問を閉じられます。再開できるのは管理者に限ります。

#### パスパラメータ

| 項目 | 内容 |
| --- | --- |
| `questionId` | 質問 ID |

#### リクエストボディ

| 項目 | 必須 | 内容 |
| --- | --- | --- |
| `status` | 必須 | 閉じる場合は `closed`、再開する場合は `open` |

#### レスポンス

成功時は `200 OK` で保存した質問を返します。含まれる項目は `id`、`title`、`body`、`status`、`category`、`author`、`createdAt`、`updatedAt`、`interested`、`interestCount`、`permissions` です。`permissions` は保存後の状態における実行者の操作権限で、質問詳細と同じ形式です。

#### 補足

- 閉じた質問も閲覧でき、新規回答や本人による編集ができます。
- 権限のある利用者が現在と同じ状態を指定した場合も `200 OK` を返します。状態が実際に変わったときに `updatedAt` を更新します。
- 権限がない場合は `403 Forbidden` を返します。質問が存在しない場合は `404 Not Found` を返します。

### `POST /api/questions/{questionId}/interest`

質問に自分の「気になる」を付けます。質問者本人も操作でき、閉じた質問にも付けられます。

#### パスパラメータ

| 項目 | 内容 |
| --- | --- |
| `questionId` | 質問 ID |

#### レスポンス

成功時は `200 OK` で次の項目を返します。

| 項目 | 内容 |
| --- | --- |
| `id` | 質問 ID |
| `interested` | 操作後に閲覧者自身が「気になる」を付けているか |
| `interestCount` | 操作後に「気になる」を付けている部員の合計人数 |

#### 補足

- リクエストボディなしで送ります。
- 既に付けている状態で再送しても、「気になる」は部員ごとに 1 つまでで、`200 OK` と操作後の状態および人数を返します。
- 質問が存在しない場合は `404 Not Found` を返します。

### `DELETE /api/questions/{questionId}/interest`

質問に付けた自分の「気になる」を外します。質問者本人も操作でき、閉じた質問からも外せます。

#### パスパラメータ

| 項目 | 内容 |
| --- | --- |
| `questionId` | 質問 ID |

#### レスポンス

成功時は `200 OK` で次の項目を返します。

| 項目 | 内容 |
| --- | --- |
| `id` | 質問 ID |
| `interested` | 操作後に閲覧者自身が「気になる」を付けているか |
| `interestCount` | 操作後に「気になる」を付けている部員の合計人数 |

#### 補足

- リクエストボディなしで送ります。
- 付けていない状態で送っても、`200 OK` と操作後の状態および人数を返します。
- 質問が存在しない場合は `404 Not Found` を返します。

### `GET /api/questions/{questionId}/interested-members`

質問に「気になる」を付けている部員を取得します。認証済みの部員なら誰でも取得できます。

#### パスパラメータ

| 項目 | 内容 |
| --- | --- |
| `questionId` | 質問 ID |

#### レスポンス

成功時は `200 OK` で次の項目を返します。

| 項目 | 内容 |
| --- | --- |
| `items` | 「気になる」を付けている部員の全件配列。各要素は `traqId` と現在の `displayName` を含む。 |

#### 補足

- `items` は traQ ID の昇順で返します。付けている部員がいない場合は空配列です。
- 質問が存在しない場合は `404 Not Found` を返します。

### `POST /api/questions/{questionId}/answers`

質問に回答を投稿します。閉じた質問にも回答できます。

#### パスパラメータ

| 項目 | 内容 |
| --- | --- |
| `questionId` | 質問 ID |

#### リクエストボディ

| 項目 | 必須 | 内容 |
| --- | --- | --- |
| `body` | 必須 | 本文。1 文字以上 20,000 文字以下の Markdown 文字列で、空白のみ不可。 |

#### レスポンス

成功時は `201 Created` で作成した回答を返します。含まれる項目は `id`、`questionId`、`body`、`author`、`createdAt`、`updatedAt` です。

#### 補足

- 質問者も自分の質問に回答でき、同じ部員が同じ質問に複数回回答できます。
- 再送を含め、成功した `POST` ごとに新しい回答を作成します。
- 投稿時の `createdAt` と `updatedAt` は同じです。
- 質問が存在しない場合は `404 Not Found` を返します。

### `PATCH /api/answers/{answerId}`

自分の回答を編集します。閉じた質問の回答も本人が編集できます。実行できるのは投稿者本人のみです。

#### パスパラメータ

| 項目 | 内容 |
| --- | --- |
| `answerId` | 回答 ID |

#### リクエストボディ

| 項目 | 必須 | 内容 |
| --- | --- | --- |
| `body` | 必須 | 本文。1 文字以上 20,000 文字以下の Markdown 文字列で、空白のみ不可。 |

#### レスポンス

成功時は `200 OK` で保存した回答を返します。含まれる項目は `id`、`questionId`、`body`、`author`、`createdAt`、`updatedAt` です。

#### 補足

- 同じ項目を続けて更新した場合は、サーバーが後から保存した値を採用します。
- 本文が実際に変わったときに `updatedAt` を更新します。
- 他人の回答を編集しようとした場合は `403 Forbidden` を返します。回答が存在しない場合は `404 Not Found` を返します。

### `GET /api/me`

自分のプロフィールを取得します。

#### レスポンス

成功時は `200 OK` でプロフィールを返します。含まれる項目は `displayName` と `traqId` です。

#### 補足

- 表示名の初期値は traQ ID です。

### `PATCH /api/me`

自分の表示名を変更します。

#### リクエストボディ

| 項目 | 必須 | 内容 |
| --- | --- | --- |
| `displayName` | 必須 | 表示名。1 文字以上 32 文字以下で、空白のみ不可。 |

#### レスポンス

成功時は `200 OK` で更新後のプロフィールを返します。含まれる項目は `displayName` と `traqId` です。

#### 補足

- 本人が知恵袋で表示名を変更すると、過去の投稿にも現在の表示名が反映されます。
- 表示名の重複は許可されます。投稿者の識別や権限の照合には traQ ID の表記を使います。

## 共通仕様

### リクエストとレスポンス

- リクエストボディがある操作では、JSON のボディと `Content-Type: application/json` ヘッダーを送ります。
- レスポンスは JSON で、各 API に示すオブジェクトが最上位に入ります。
- 空のオブジェクト、`null`、仕様にない項目を含む書き込み要求は `400 Bad Request` になります。
- 書き込み時は、質問詳細の `permissions` とは別にサーバーでも権限を確認します。

### データ形式

| 項目 | 仕様 |
| --- | --- |
| ID | 質問と回答の ID は 1 以上 2,147,483,647 以下の正の 32 ビット整数です。レスポンスでは JSON 数値として返します。 |
| 日時 | マイクロ秒精度の UTC の RFC 3339 形式です。投稿時の `createdAt` と `updatedAt` は同じで、本文、タイトル、カテゴリ、状態が実際に変わったときに `updatedAt` を更新します。 |
| 文字数と空白 | 入力上限はタイトルが 120 文字、本文が 20,000 文字、表示名が 32 文字です。文字数は Unicode コードポイントで数えます。空文字列と Unicode の空白文字だけで構成された値は `400 Bad Request` になります。 |
| 本文 | Markdown 文字列として扱い、改行と空白をそのまま保存します。 |
| カテゴリ | `algorithm`、`SysAd`、`graphics`、`sound`、`CTF`、`game`、`kaggle`、`Univ`、`日常` のいずれかです。大文字小文字を区別します。 |
| 気になる | `interested` は閲覧者自身が付けているか、`interestCount` は付けている部員の合計人数を表します。 |
| プロフィールと投稿者 | `displayName` と `traqId` を含みます。表示名の初期値は traQ ID です。表示名の重複は許可し、投稿者の識別や権限の照合には traQ ID の表記を使います。 |

### エラー

エラーの詳細は JSON の `message` フィールドに文字列として入ります。

| ステータス | 条件 |
| --- | --- |
| `400 Bad Request` | ID、ページ指定、JSON、または入力値が不正 |
| `401 Unauthorized` | 利用者を識別できない。`X-Forwarded-User` がない、または traQ ID の形式でない。 |
| `403 Forbidden` | 識別した利用者が部員に該当しない、または対象の操作権限がない |
| `404 Not Found` | 指定された質問または回答が存在しない |
| `413 Request Entity Too Large` | リクエストボディが 1 MiB を超えている |
| `500 Internal Server Error` | サーバーで予期しない障害が発生した |

## ローカル開発での利用

ブラウザーからは Vite の開発用プロキシを通して同じオリジンの `/api` を呼び出します。プロキシが認証ヘッダーを自動で付けます。[クライアントの起動手順](../client/README.md)

バックエンドの起動は、リポジトリのルートから `mise run server` を実行します。起動すると `http://127.0.0.1:8080` で API を呼び出せます。[サーバーの起動手順](../server/README.md)

Vite の開発用プロキシは `/api` をバックエンドに転送し、次の環境変数で動作を変更できます。設定を変更したら Vite を再起動します。[クライアント設定](../client/README.md#開発) · [Vite のプロキシ設定](https://vite.dev/config/server-options#server-proxy)

| 環境変数 | 内容 |
| --- | --- |
| `QA_DEV_TRAQ_ID` | プロキシが `X-Forwarded-User` に上書きする traQ ID。既定値は `mock-alice`。 |
| `QA_DEV_API_TARGET` | `/api` の転送先 |

### 直接呼び出す場合

ローカルで API を直接呼び出すときは、すべての操作に `X-Forwarded-User` で traQ ID を渡します。traQ ID の形式であれば任意の ID を使えます。開発環境では `mock-admin` が管理者です。

```bash
curl -H 'X-Forwarded-User: mock-alice' \
  http://127.0.0.1:8080/api/questions

curl -H 'X-Forwarded-User: mock-alice' -H 'Content-Type: application/json' \
  -d '{"title":"最初の質問","body":"Markdown で質問を書けます。","category":"日常"}' \
  http://127.0.0.1:8080/api/questions
```
