# traP 知恵袋 バックエンド API

API の仕様は [OpenAPI 0.2.0](../openapi/openapi.yaml) で定義しています。フロントエンドの型は `pnpm --dir client run codegen` で生成します。

## 実装状況

Go サーバーと DB は OpenAPI 0.2.0 に対応しています。フロントエンドが使用する API は、[MSW と Go サーバーを切り替えて確認できます](../client/README.md#開発)。

| 機能 | 対応状況 |
| --- | --- |
| 質問・回答 | 画面と MSW は質問・回答の投稿と編集、質問の手動クローズに対応しています。編集とクローズの操作は `permissions.isAuthor` と `permissions.canClose` に応じて表示します。 |
| タグ | 画面と MSW はタグ候補の取得、質問作成時のタグ指定、作成後の専用 `PUT` による更新に対応しています。 |
| 質問一覧 | 画面・MSW・Go サーバーのいずれも、全文検索・ベクトル検索、カテゴリ・単一タグ・質問者・開閉状態・回答の有無での絞り込み、質問者の入力補完、更新順・新着順・回答数順・気になる順・関連度順に対応しています。複数タグの AND 絞り込みは Go サーバーのみ対応しています。 |
| リアクション | 画面・MSW・Go サーバーのいずれも、質問への「気になる」・スタンプ、回答へのハート・スタンプの付与と取り消し、traQ スタンプの一覧・画像中継に対応しています。スタンプには付与した部員と各自の回数が含まれます。「気になる」を付けた部員の一覧の公開、未読管理、既読化、および自分の「気になる」質問一覧の取得は Go サーバーのみ対応しています。 |
| ファイル添付 | ファイルのアップロード、メタデータ取得、本体の中継配信、削除は Go サーバーのみ対応しています。 |
| プロフィール | 自分のプロフィール取得・更新（`displayName`・`bio`）と他部員のプロフィール取得は Go サーバーのみ対応しています。 |
| 自動クローズ・回答通知 | どちらも未実装です。自動クローズは期間と起点、質問者への回答通知は通知方法が決まり次第追加します。 |

MSW の意味検索は、検索語と質問・回答に共通する連続した2文字の組（bigram）の割合で関連度を近似します。Go サーバーでのベクトル検索とは結果や順位が異なります。

カテゴリは Go サーバー、DB、フロントエンド、MSW で共通の 6 種類です。大文字と小文字を区別します。API では ID のみを扱い、表示名はフロントエンド側で ID から対応付けます。質問一覧では `category=all` または指定なしで全カテゴリを対象にします。

| ID | 表示名 |
| --- | --- |
| `creation` | 創作・アイデア |
| `programming` | プログラミング |
| `study` | 学業・研究 |
| `life` | 趣味・生活 |
| `relationship` | 交流・traP |
| `other` | その他 |

## 合意事項と設計上の選択

| 項目 | 内容 |
| --- | --- |
| 分類と検索 | すべての質問にカテゴリが 1 つ必要です。タグは全部員が編集できます。字句による全文検索とベクトル検索を併存させ、どちらもカテゴリ・タグ・質問者・開閉状態・回答の有無での絞り込みと併用できます。 |
| 質問の開閉 | 手動で閉じられるのは質問者だけです。自動クローズも予定しています。クローズ後は再開できません。`closed` でも回答の投稿、質問・回答・タグの編集、リアクションができます。回答の有無は開閉状態とは別に絞り込めます。 |
| リアクション | 質問への「気になる」・スタンプ、質問者から回答へのハート、部員から回答へのスタンプを扱います。「気になる」とハートは同じ操作を再送しても結果が変わりません。スタンプは同じ投稿に同じ種類を複数回付けられ、取り消しでは自分が付けた分をすべて外します。 |
| 編集と通知 | 質問・回答は後から編集できます。編集履歴は残さず、作成日時と更新日時を保持します。質問者への回答通知はサーバーが担い、通知方法に依存する API は設けません。 |
| ファイル添付 | traQ 準拠の方式とし、`/api/files` でアップロードしたファイルの URL（`{origin}/files/{fileId}`）を質問・回答の Markdown 本文へ記載します。ファイル種別は制限せず上限 30 MiB とし、本体は Cloudflare R2 に保存してバックエンド経由で `Content-Disposition: attachment` 付きで中継配信します。削除できるのはアップロードした本人だけで、どの質問・回答にも使われなかったファイルの自動削除は行いません。 |

### 保留事項

- 投稿期間による絞り込み。
- サービスの正式名称。
- 自動クローズの期間と起点、お礼コメントとクローズ通知。
- 回答へのグッド、リアクションした人の公開範囲。
- 通知方法・設定・購読、カテゴリマスター、レベル、個人指定、類似質問、「解決済み」などの追加ステータス。
- 添付ファイルの画像サムネイル生成、どの質問・回答にも使われなかったファイルの自動削除。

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

質問作成時は `updatedAt` と `lastActivityAt` がどちらも `createdAt` と同じです。その後の更新規則は次のとおりです。

| 操作 | 質問の `updatedAt` | 質問の `lastActivityAt` |
| --- | --- | --- |
| 質問のタイトル・本文の変更 | 更新 | 更新 |
| カテゴリのみの変更 | 更新 | 維持 |
| 回答の投稿・本文変更 | 維持 | 更新 |
| タグの追加・削除・並べ替え | 更新 | 維持 |
| 手動・自動クローズ（`open` → `closed`） | 更新 | 維持 |
| 「気になる」・既読化・ハート・スタンプの操作、内容が変わらない再送 | 維持 | 維持 |

クローズ後も同じ規則を適用します。例えば、閉じた質問に回答すると `answerCount` が 1 増え、質問の `lastActivityAt` が更新されます。`status` は `closed` のままで、質問の `updatedAt` も変わりません。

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

## ローカル開発での利用

ブラウザーからは Vite の開発用プロキシを通して同じオリジンの `/api` を呼び出します。プロキシが認証ヘッダーを自動で付けます。[クライアントの起動手順](../client/README.md)

バックエンドの起動は、リポジトリのルートから `mise run server` を実行します。起動すると `http://127.0.0.1:8080` で API を呼び出せます。[サーバーの起動手順](../server/README.md)

ベクトル検索は既定で `EMBEDDING_API_BASE_URL` を要求し、未設定のまま起動するとエラーになります。ローカルで外部の埋め込み API を用意せずに起動する場合は `EMBEDDING_PROVIDER=fake` または `disabled` を指定します。

| 環境変数 | 内容 |
| --- | --- |
| `EMBEDDING_PROVIDER` | 既定は `http`。`fake` を指定すると外部 API を使わずローカル用の簡易ベクトル生成で動作する。`disabled` を指定するとベクトル検索を無効化し、`vectorQuery` を指定した検索で `503` を返す。 |
| `EMBEDDING_API_BASE_URL` | `EMBEDDING_PROVIDER` が `http` または省略時に必須となる、外部のテキスト埋め込み API のベース URL |
| `EMBEDDING_API_KEY` | 外部のテキスト埋め込み API の認証キー |
| `VECTOR_SEARCH_MIN_SCORE` | ベクトル検索で一致とみなす類似度の下限値。`-1` から `1` の数値で指定し、省略時は `0.4` になる。 |

スタンプ連携は既定で traQ BOT トークンを要求し、未設定のまま起動するとエラーになります。ローカルでトークンを用意せずに起動する場合は `TRAQ_STAMP_PROVIDER=fake` または `disabled` を指定します。

| 環境変数 | 内容 |
| --- | --- |
| `TRAQ_STAMP_PROVIDER` | 既定は `traq`。`fake` を指定するとローカル開発用の固定ダミースタンプとダミー PNG 画像を返す。`disabled` を指定するとスタンプ連携を無効化し、`GET /api/stamps` と `GET /api/stamps/{stampId}/image` は `503`、スタンプ付与時の存在確認はスキップする。 |
| `TRAQ_BOT_ACCESS_TOKEN` | `TRAQ_STAMP_PROVIDER` が `traq` または省略時に必須となる traQ BOT のアクセストークン |
| `TRAQ_API_BASE_URL` | traQ API のベース URL。省略時は `https://q.trap.jp/api/v3` になる。 |

ファイルストレージは既定で Cloudflare R2 の認証情報を要求し、未設定のまま起動するとエラーになります。ローカルで R2 を用意せずに起動する場合は `FILE_STORAGE_PROVIDER=local` または `disabled` を指定します。

| 環境変数 | 内容 |
| --- | --- |
| `FILE_STORAGE_PROVIDER` | 既定は `r2`。`local` を指定するとローカルディレクトリにファイルを保存する。`disabled` を指定するとファイル機能を無効化し、各 `/api/files` エンドポイントで `503` を返す。 |
| `FILE_STORAGE_LOCAL_DIR` | `FILE_STORAGE_PROVIDER=local` のときの保存先ディレクトリ。絶対パス・相対パスどちらも指定でき、相対パスはサーバーの実行ディレクトリ基準で解決される。省略時は `uploads`（`mise run server` では `server/uploads`）を使う。 |
| `R2_ACCOUNT_ID` | Cloudflare R2 のアカウント ID。`R2_ENDPOINT` 省略時に `https://<R2_ACCOUNT_ID>.r2.cloudflarestorage.com` を組み立てる。両方指定した場合は `R2_ENDPOINT` を優先する。 |
| `R2_ENDPOINT` | Cloudflare R2（S3 互換 API）のエンドポイント URL。省略時は `https://<R2_ACCOUNT_ID>.r2.cloudflarestorage.com` になる。 |
| `R2_BUCKET` | Cloudflare R2 のバケット名（`r2` 指定時は必須） |
| `R2_ACCESS_KEY_ID` | Cloudflare R2 のアクセスキー ID（`r2` 指定時は必須） |
| `R2_SECRET_ACCESS_KEY` | Cloudflare R2 のシークレットアクセスキー（`r2` 指定時は必須） |

Vite の開発用プロキシは `/api` をバックエンドに転送し、次の環境変数で動作を変更できます。設定を変更したら Vite を再起動します。[クライアント設定](../client/README.md#開発) · [Vite のプロキシ設定](https://vite.dev/config/server-options#server-proxy)

| 環境変数 | 内容 |
| --- | --- |
| `QA_DEV_TRAQ_ID` | プロキシが `X-Forwarded-User` に上書きする traQ ID。既定値は `mock-alice`。 |
| `QA_DEV_API_TARGET` | `/api` の転送先 |

### 直接呼び出す場合

ローカルで API を直接呼び出すときは、すべての操作に `X-Forwarded-User` で traQ ID を渡します。traQ ID の形式であれば任意の ID を使えます。

以下は API を直接呼び出す例です。

```bash
curl -H 'X-Forwarded-User: mock-alice' \
  http://127.0.0.1:8080/api/questions

curl -H 'X-Forwarded-User: mock-alice' -H 'Content-Type: application/json' \
  -d '{"title":"最初の質問","body":"Markdown で質問を書けます。","category":"programming"}' \
  http://127.0.0.1:8080/api/questions
```
