# traP 知恵袋 バックエンド API

API の仕様は [OpenAPI 0.2.0](../openapi/openapi.yaml) で定義しています。フロントエンドの型は `pnpm --dir client run codegen` で生成します。

実装状況や設計上の選択は [実装状況と設計上の選択](./design-decisions.md)、ローカル開発での利用方法は [ローカル開発での利用](./local-dev.md) を参照してください。

## エンドポイント一覧

複数エンドポイントで共有されるレスポンス型の詳細は [共通レスポンス型](./backend-api/response-types.md) を参照してください。

| メソッド | パス | 概要 | 成功時 | レスポンス型 |
| --- | --- | --- | --- | --- |
| `GET` | [`/api/tags`](./backend-api/tags-list.md) | 使用中のタグ一覧・入力補完候補を取得する | `200` | [`TagList`](./backend-api/tags-list.md#レスポンス) |
| `GET` | [`/api/authors`](./backend-api/authors-list.md) | 質問者の入力補完候補を取得する | `200` | [`AuthorList`](./backend-api/authors-list.md#レスポンス) |
| `GET` | [`/api/stamps`](./backend-api/stamps-list.md) | traQ スタンプの一覧・入力補完候補を取得する | `200` | [`StampList`](./backend-api/stamps-list.md#レスポンス) |
| `GET` | [`/api/stamps/{stampId}/image`](./backend-api/stamps-image-get.md) | traQ スタンプの画像を取得する | `200` | 画像バイナリ（`image/*`） |
| `POST` | [`/api/files`](./backend-api/files-upload.md) | ファイルをアップロードする | `201` | [`FileMeta`](./backend-api/response-types.md#filemeta) |
| `GET` | [`/api/files/{fileId}`](./backend-api/files-get.md) | ファイル本体を取得する | `200` | ファイルバイナリ（`*/*`） |
| `GET` | [`/api/files/{fileId}/meta`](./backend-api/files-meta-get.md) | ファイルのメタデータを取得する | `200` | [`FileMeta`](./backend-api/response-types.md#filemeta) |
| `DELETE` | [`/api/files/{fileId}`](./backend-api/files-delete.md) | 自分がアップロードしたファイルを削除する | `204` | なし |
| `GET` | [`/api/questions`](./backend-api/questions-list.md) | 質問を検索する | `200` | [`QuestionPage`](./backend-api/questions-list.md#レスポンス) |
| `POST` | [`/api/questions`](./backend-api/questions-create.md) | 質問を投稿する | `201` | [`Question`](./backend-api/response-types.md#question) |
| `GET` | [`/api/questions/{questionId}`](./backend-api/questions-get.md) | 質問詳細と回答を取得する | `200` | [`QuestionDetail`](./backend-api/questions-get.md#レスポンス) |
| `PATCH` | [`/api/questions/{questionId}`](./backend-api/questions-update.md) | 自分の質問を編集する | `200` | [`Question`](./backend-api/response-types.md#question) |
| `PUT` | [`/api/questions/{questionId}/tags`](./backend-api/questions-tags-replace.md) | 質問のタグを置き換える | `200` | [`Question`](./backend-api/response-types.md#question) |
| `POST` | [`/api/questions/{questionId}/close`](./backend-api/questions-close.md) | 自分の質問を閉じる | `200` | [`ClosedQuestion`](./backend-api/questions-close.md#レスポンス) |
| `POST` | [`/api/questions/{questionId}/interest`](./backend-api/questions-interest-add.md) | 自分の「気になる」を付ける | `200` | [`QuestionReactions`](./backend-api/response-types.md#questionreactions) |
| `DELETE` | [`/api/questions/{questionId}/interest`](./backend-api/questions-interest-remove.md) | 自分の「気になる」を外す | `200` | [`QuestionReactions`](./backend-api/response-types.md#questionreactions) |
| `POST` | [`/api/questions/{questionId}/read`](./backend-api/questions-read.md) | 質問の未読回答を既読にする | `200` | [`QuestionReactions`](./backend-api/response-types.md#questionreactions) |
| `POST` | [`/api/questions/{questionId}/stamps/{stampId}`](./backend-api/questions-stamps-add.md) | 質問にスタンプを付ける | `200` | [`QuestionReactions`](./backend-api/response-types.md#questionreactions) |
| `DELETE` | [`/api/questions/{questionId}/stamps/{stampId}`](./backend-api/questions-stamps-remove.md) | 質問に自分が付けたスタンプを取り消す | `200` | [`QuestionReactions`](./backend-api/response-types.md#questionreactions) |
| `POST` | [`/api/questions/{questionId}/answers`](./backend-api/answers-create.md) | 質問に回答を投稿する | `201` | [`Answer`](./backend-api/response-types.md#answer) |
| `PATCH` | [`/api/answers/{answerId}`](./backend-api/answers-update.md) | 自分の回答を編集する | `200` | [`Answer`](./backend-api/response-types.md#answer) |
| `POST` | [`/api/answers/{answerId}/heart`](./backend-api/answers-heart-add.md) | 質問者が回答にハートを付ける | `200` | [`AnswerReactions`](./backend-api/response-types.md#answerreactions) |
| `DELETE` | [`/api/answers/{answerId}/heart`](./backend-api/answers-heart-remove.md) | 質問者が回答のハートを取り消す | `200` | [`AnswerReactions`](./backend-api/response-types.md#answerreactions) |
| `POST` | [`/api/answers/{answerId}/stamps/{stampId}`](./backend-api/answers-stamps-add.md) | 回答にスタンプを付ける | `200` | [`AnswerReactions`](./backend-api/response-types.md#answerreactions) |
| `DELETE` | [`/api/answers/{answerId}/stamps/{stampId}`](./backend-api/answers-stamps-remove.md) | 回答に自分が付けたスタンプを取り消す | `200` | [`AnswerReactions`](./backend-api/response-types.md#answerreactions) |
| `GET` | [`/api/me`](./backend-api/me-get.md) | 自分のプロフィールを取得する | `200` | [`MemberProfileDetail`](./backend-api/response-types.md#memberprofiledetail) |
| `PATCH` | [`/api/me`](./backend-api/me-update.md) | 自分のプロフィールを変更する | `200` | [`MemberProfileDetail`](./backend-api/response-types.md#memberprofiledetail) |
| `GET` | [`/api/me/interests`](./backend-api/me-interests-list.md) | 自分が「気になる」を付けている質問の一覧を取得する | `200` | [`InterestedQuestionPage`](./backend-api/me-interests-list.md#レスポンス) |
| `GET` | [`/api/members/{traqId}`](./backend-api/members-get.md) | 指定した部員のプロフィールを取得する | `200` | [`MemberProfileDetail`](./backend-api/response-types.md#memberprofiledetail) |

## 共通仕様

### リクエストとレスポンス

- リクエストボディがある操作では、JSON のボディと `Content-Type: application/json` ヘッダーを送ります。`POST /api/files` のみ `Content-Type: multipart/form-data` を送ります。
- レスポンスは原則 JSON で、各 API に示すオブジェクトが最上位に入ります。`GET /api/stamps/{stampId}/image` と `GET /api/files/{fileId}` の成功時はバイナリ、`DELETE /api/files/{fileId}` の成功時はボディなし（`204`）を返します。
- JSON ボディが必要な操作で空オブジェクト、`null`、仕様にない項目を送ると `400 Bad Request` になります。
- 仕様にないクエリパラメータは無視されます。
- サーバーは書き込み時に部員資格を確認し、本人に限る操作では認証済みの traQ ID を対象の投稿者と照合します。
- 同じ項目への編集が重なった場合は後から保存した値を採用します。タグは配列全体を 1 項目として扱います。

### データ形式

| 項目 | 仕様 |
| --- | --- |
| ID | 質問・回答の ID は 1 以上 2,147,483,647 以下の正の 32 ビット整数です。レスポンスでは JSON 数値として返します。 |
| 日時 | マイクロ秒精度の UTC の RFC 3339 形式です。投稿時の `createdAt` と `updatedAt` は同じです。質問の更新規則は [質問の日時更新規則](#質問の日時更新規則) を参照してください。回答は本文が変わったときに `updatedAt` を更新します。 |
| 文字数と空白 | 入力上限はタイトルが 120 文字、本文が 20,000 文字、表示名が 32 文字、`bio` が 1,000 文字、タグが 32 文字、`fullText` と `vectorQuery` が 500 文字、`author` が 32 文字、入力補完の `query` が 32 文字です。文字数は Unicode コードポイントで数えます。`bio` を除き、空文字列と Unicode の空白文字だけで構成された値は `400 Bad Request` になります。`bio` は空文字列や空白のみの文字列もそのまま保存します。 |
| 本文 | Markdown 文字列として扱い、改行と空白をそのまま保存します。 |
| カテゴリ | 質問の `category` は必須の文字列です。作成・編集・検索・レスポンスで同じ `Category` enum を使います。検索専用の `all` を作成・編集で指定すると `400 Bad Request` になります。 |
| 気になる | `interested` は閲覧者自身が付けているか、`interestCount` は付けている部員の人数、`interestedMembers` は付けている部員の一覧、`unreadCount` は閲覧者自身の未読回答数を表します。 |
| プロフィールと投稿者 | 投稿者情報（`MemberProfile`）には `displayName` と `traqId` を含み、プロフィール詳細（`MemberProfileDetail`）には加えて `bio` を含みます。表示名の初期値は traQ ID、`bio` の初期値は空文字列です。`bio` は Markdown 文字列として扱い、改行と空白をそのまま保存します。表示名の重複は許可し、投稿者の識別や権限の照合には traQ ID の表記を使います。 |

### 質問の日時更新規則

質問作成時は `updatedAt` と `lastActivityAt` がどちらも `createdAt` と同じで、`closedAt` は `null` です。その後の更新規則は次のとおりです。

| 操作 | 質問の `updatedAt` | 質問の `lastActivityAt` | 質問の `closedAt` |
| --- | --- | --- | --- |
| 質問のタイトル・本文の変更 | 更新 | 更新 | 維持 |
| カテゴリのみの変更 | 更新 | 維持 | 維持 |
| 回答の投稿・本文変更 | 維持 | 更新 | 維持 |
| タグの追加・削除・並べ替え | 更新 | 維持 | 維持 |
| 手動・自動クローズ（`open` → `closed`） | 更新 | 維持 | `updatedAt` と同じ日時を設定 |
| 「気になる」・既読化・ハート・スタンプの操作、内容が変わらない再送 | 維持 | 維持 | 維持 |

クローズ後も同じ規則を適用します。例えば、閉じた質問に回答すると `answerCount` が 1 増え、質問の `lastActivityAt` が更新されます。`status` は `closed` のままで、質問の `updatedAt` と `closedAt` も変わりません。

### エラー

エラーの詳細は JSON の `message` フィールドに文字列として入ります。

| ステータス | 条件 |
| --- | --- |
| `400 Bad Request` | ID、検索条件、ページ指定、JSON、または入力値が不正 |
| `401 Unauthorized` | 利用者を識別できない。`X-Forwarded-User` がない、または traQ ID の形式でない。 |
| `403 Forbidden` | 識別した利用者が部員に該当しない、または対象の操作権限がない。他人の投稿の編集、質問者以外によるクローズやハートの付与・取り消し、アップロード者以外によるファイル削除が該当する。 |
| `404 Not Found` | 指定された質問、回答、スタンプ、またはファイルが存在しない |
| `413 Request Entity Too Large` | JSON のリクエストボディが 1 MiB を超えている、または `POST /api/files` のファイルが 30 MiB を超えている |
| `500 Internal Server Error` | サーバーで予期しない障害が発生した |
| `503 Service Unavailable` | ベクトル検索、スタンプ連携、またはファイルストレージが未設定、または一時的に利用できない |
