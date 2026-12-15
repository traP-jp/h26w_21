# traP 知恵袋 バックエンド API

[OpenAPI 0.2.0](../openapi/openapi.yaml) は Phase 1 で定めた移行先の仕様です。型は `pnpm --dir client run codegen` で生成します。

## 現行実装からの移行

**現在の Go サーバーと MSW はまだこの仕様に対応していません。** 生成型だけを切り替えても、新しい操作や権限は有効になりません。

| 対象 | 現行実装 | 移行先 |
| --- | --- | --- |
| 質問の作成・編集 | Go サーバーと MSW はどちらもタイトル・本文・カテゴリ名（`category`）を受け付ける。MSW は作成・編集時に `tags` も指定できる | カテゴリは `categoryId` で指定。作成時の `tags` は任意で、作成後は専用の `PUT` で編集 |
| 質問一覧 | Go サーバーはカテゴリ名での絞り込み、新着順・気になる順に対応。MSW はキーワード検索などにも対応 | キーワード・カテゴリ・タグ・開閉状態・回答の有無での検索、最終更新順・回答数順に対応 |
| クローズ | Go サーバーの `PATCH /api/questions/{questionId}/status` では質問者と管理者が閉じられ、管理者だけが再開できる | `POST /api/questions/{questionId}/close` に置換。手動クローズは質問者のみで、再開不可。`canChangeStatus` を `canClose` に変更 |
| 「気になる」の公開範囲 | 現行サーバーの `GET /api/questions/{questionId}/interested-members` は全部員が閲覧可能 | 公開方針が決まるまで部員一覧を仕様から除外。移行時にサーバー側のルートも見直す |
| 回答 | サーバーにリアクション、通知は未実装 | ハートとスタンプを追加。質問者に回答を通知する |

現行の Go サーバーで指定できる `category` は `algorithm`、`SysAd`、`graphics`、`sound`、`CTF`、`game`、`kaggle`、`Univ`、`日常` です。大文字と小文字を区別します。質問一覧では `category=all` または指定なしで全カテゴリを対象にします。

## 合意事項と設計上の選択

- **分類と検索**　カテゴリは班名に限定せず、「役員会」は設けません。タグは検索に利用し、全部員が編集できます。今回の設計では新規質問にカテゴリを 1 つ必須とし、既存の未分類の質問は `category: null` で表します。従来の画面で使えたキーワード検索もタグ検索と併用できます。
- **質問の開閉**　手動で閉じられるのは質問者だけです。自動クローズも行い、どちらの場合も再開できません。今回の設計では状態を `open` と `closed` に限定し、回答の有無は別の条件として指定できます。
- **リアクション**　質問への「気になる」、質問者から回答へのハート、部員から回答へのスタンプを扱います。今回の設計ではハートとスタンプは付与だけを定義し、再送しても重複しません。
- **編集と通知**　質問・回答は後から編集できます。編集履歴は残さず、作成日時と更新日時を保持します。質問者への回答通知はサーバーが担い、通知方法に依存する API は設けません。

### 保留事項

- カテゴリ名・件数、サービスの正式名称。
- 自動クローズの期間と起点、クローズ後の追加投稿・編集・補足の扱い、お礼コメントとクローズ通知。
- 質問へのスタンプ、回答へのグッド、リアクションした人の公開範囲、ハートとスタンプの解除、スタンプの取得元。
- 通知方法・設定・購読、カテゴリマスター、レベル、個人指定、類似質問、「解決済み」などの追加ステータス。

## エンドポイント一覧

| メソッド | パス | 概要 | 成功時 |
| --- | --- | --- | --- |
| `GET` | [`/api/categories`](#get-apicategories) | カテゴリ一覧を取得する | `200` |
| `GET` | [`/api/tags`](#get-apitags) | 使用中のタグを取得する | `200` |
| `GET` | [`/api/questions`](#get-apiquestions) | 質問を検索する | `200` |
| `POST` | [`/api/questions`](#post-apiquestions) | 質問を投稿する | `201` |
| `GET` | [`/api/questions/{questionId}`](#get-apiquestionsquestionid) | 質問詳細と回答を取得する | `200` |
| `PATCH` | [`/api/questions/{questionId}`](#patch-apiquestionsquestionid) | 自分の質問を編集する | `200` |
| `PUT` | [`/api/questions/{questionId}/tags`](#put-apiquestionsquestionidtags) | 質問のタグを置き換える | `200` |
| `POST` | [`/api/questions/{questionId}/close`](#post-apiquestionsquestionidclose) | 自分の質問を閉じる | `200` |
| `POST` | [`/api/questions/{questionId}/interest`](#post-apiquestionsquestionidinterest) | 自分の「気になる」を付ける | `200` |
| `DELETE` | [`/api/questions/{questionId}/interest`](#delete-apiquestionsquestionidinterest) | 自分の「気になる」を外す | `200` |
| `POST` | [`/api/questions/{questionId}/answers`](#post-apiquestionsquestionidanswers) | 質問に回答を投稿する | `201` |
| `PATCH` | [`/api/answers/{answerId}`](#patch-apianswersanswerid) | 自分の回答を編集する | `200` |
| `POST` | [`/api/answers/{answerId}/heart`](#post-apianswersansweridheart) | 質問者が回答にハートを付ける | `200` |
| `POST` | [`/api/answers/{answerId}/stamps/{stampId}`](#post-apianswersansweridstampsstampid) | 回答にスタンプを付ける | `200` |
| `GET` | [`/api/me`](#get-apime) | 自分のプロフィールを取得する | `200` |
| `PATCH` | [`/api/me`](#patch-apime) | 自分の表示名を変更する | `200` |

## API リファレンス

### `GET /api/categories`

選択可能なカテゴリを表示順に返します。名称をコードに固定せず、取得した `id` を作成・編集・検索に使用します。以下の名称と ID は例です。

```json
{"items":[{"id":1,"name":"ゲーム制作"}]}
```

### `GET /api/tags`

質問に付いているタグを重複なく返します。入力補完用の一覧で、未登録の名前も投稿時や編集時に指定できます。

```json
{"items":["Vue","TypeScript"]}
```

タグ名には表示用の先頭の `#`、前後の空白、改行を含めません。空文字や同じタグの重複は `400` です。大文字と小文字を区別します。

### `GET /api/questions`

指定した条件をすべて満たす質問を返します。各パラメータは任意で、同じパラメータの複数指定、空文字、不正な値は `400` です。

| パラメータ | 既定値 | 内容 |
| --- | --- | --- |
| `keyword` | 指定なし | タイトル・カテゴリ名・質問者の `@traQ ID` のいずれかに部分一致。大文字と小文字を区別せず、前後の空白を除く。空文字・空白のみは不可 |
| `categoryId` | 指定なし | カテゴリ ID が一致する質問 |
| `tag` | 指定なし | 指定したタグが付いた質問。大文字と小文字を区別して完全一致 |
| `status` | 指定なし | `open` は受付中、`closed` はクローズ済み。省略時は両方 |
| `unanswered` | 指定なし | `true` は回答が 0 件、`false` は 1 件以上。省略時は回答数を問わない |
| `page` | `1` | 1 以上の整数 |
| `pageSize` | `20` | 1 以上 100 以下の整数 |
| `sort` | `newest` | `newest` は新着順、`updated` は最終更新順、`interest` は気になる順、`answers` は回答数順 |

#### 検索例

- `GET /api/questions?keyword=vue&categoryId=1&tag=TypeScript&sort=updated` は、キーワード・カテゴリ・タグの全条件を満たす質問を最終更新順に返します。本文とタグ名はキーワードの照合対象外です。
- `GET /api/questions?keyword=%40alice` は `@alice` を検索します。質問者の ID は `alice` でも検索できます。
- `GET /api/questions?status=open&unanswered=true` は未回答タブの条件です。`unanswered=true` だけなら、回答がないまま閉じた質問も含みます。
- `GET /api/questions?status=open&sort=answers` は受付中の質問を回答数が多い順に返します。

#### 並び順と日時

絞り込み後、指定したキーの降順に並べてからページを分けます。`newest` は `createdAt`、`updated` は `lastActivityAt`、`interest` は `interestCount`、`answers` は `answerCount` を使います。同順位の場合は作成日時が新しい質問を優先し、作成日時も同じなら質問 ID が大きい順に返します。

`lastActivityAt` は質問とその全回答の `updatedAt` の最大値です。質問作成時は `createdAt` と同じです。回答を投稿・編集すると最終活動日時が変わり、質問自体の `updatedAt` は維持されます。「気になる」、ハート、スタンプ、内容が変わらない再送では変わりません。

#### レスポンス

| レスポンス | 内容 |
| --- | --- |
| `items` | `QuestionListItem` の配列。各要素は `id`、`title`、`status`、`category`、`tags`、`answerCount`、`author`、`createdAt`、`updatedAt`、`lastActivityAt`、`interested`、`interestCount` を含む |
| `page`、`pageSize` | ページ番号と 1 ページの件数 |
| `total` | 検索条件に一致した質問の総数。ページ分割前に集計 |
| `unansweredCount` | 全体の未回答件数。検索条件やページにかかわらず、`status=open` かつ `answerCount` が 0 の質問を集計 |

該当なし、または最終ページを超えた場合も `200` で空の `items` とページ情報・件数を返します。

### `POST /api/questions`

`title`、`body`、`categoryId` は必須です。`tags` の省略時は空配列として扱います。カテゴリ一覧にない ID を送ると `400` になります。

```json
{"title":"Vue の型定義について","body":"型を共有する方法を教えてください。","categoryId":1,"tags":["Vue","TypeScript"]}
```

再送を含め成功するたびに新しい質問を作成し、`201` で `Question` を返します。`Question` は一覧の項目に `body` を加えたものです。初期状態は `open` で、`createdAt` と `updatedAt` は同じです。

### `GET /api/questions/{questionId}`

`Question` に `permissions` と `answers` を加えた詳細を返します。閉じた質問も閲覧できます。回答は作成日時、回答 ID の順に昇順で全件を返し、回答がない場合は空配列です。

| 権限 | 意味 |
| --- | --- |
| `permissions.canEdit` | 質問者本人が現在タイトル・本文・カテゴリを編集できる |
| `permissions.canEditTags` | 現在タグを編集できる。質問者以外の部員も対象 |
| `permissions.canClose` | 質問者本人かつ `open` |
| `permissions.canAnswer` | 現在回答を投稿できる |
| `answers[].permissions.canEdit` | 回答者本人が現在その回答を編集できる |
| `answers[].permissions.canHeart` | 質問者本人がその回答にハートを付けられる |
| `answers[].permissions.canStamp` | その回答にスタンプを付けられる |

クローズ後の投稿や編集の可否は未決です。画面は各操作に対応する権限を参照し、サーバーは書き込み時にも権限を検査します。

### `PATCH /api/questions/{questionId}`

質問者本人が `title`、`body`、`categoryId` のうち 1 つ以上を指定します。選択できないカテゴリ、`tags` や `status` の混入は `400` です。指定された項目だけを更新し、保存した `Question` を返します。

### `PUT /api/questions/{questionId}/tags`

質問者以外の部員もタグを編集できます。`{"tags":["Vue","TypeScript"]}` で全件を置き換え、`{"tags":[]}` ですべて外します。保存した `Question` を返します。同じ配列の再送では更新日時を維持します。

### `POST /api/questions/{questionId}/close`

質問者本人がボディなしで実行し、閉じた `Question` を返します。本人以外は管理者でも `403` です。自動クローズとの競合や再送で既に閉じている場合も、本人には更新日時を維持して `200` を返します。

サーバーは別途、期限に達した質問を自動で閉じます。手動・自動とも `open` から `closed` への一方向です。再質問するときは元の質問を本文で引用し、新しい質問を投稿します。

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

### `POST /api/questions/{questionId}/answers`

`body` を指定して投稿します。質問者も回答でき、同じ部員でも成功したリクエストごとに別の回答を作成します。質問者は回答の通知を受け取ります。

`201` で `id`、`questionId`、`body`、`author`、`createdAt`、`updatedAt`、`reactions` を含む `Answer` を返します。最初の `reactions` は `{"hearted":false,"stamps":[]}` です。

### `PATCH /api/answers/{answerId}`

回答者本人が `body` を更新し、保存した `Answer` を返します。

### `POST /api/answers/{answerId}/heart`

質問者だけが自分の質問に付いた回答にハートを付けられます。ボディは不要です。再送しても回答ごとにハートは 1 つです。

### `POST /api/answers/{answerId}/stamps/{stampId}`

部員が回答にスタンプを付けます。ボディは不要です。`stampId` は空でない文字列です。同じ部員が同じ回答に同じスタンプを再送しても人数は増えません。

ハートとスタンプのどちらも、操作後の `AnswerReactions` を返します。`hearted` は質問者によるハートの有無、`count` はそのスタンプを付けた人数、`stamped` は閲覧者自身が付けたかどうかを表します。

```json
{"hearted":true,"stamps":[{"stampId":"thanks","count":2,"stamped":true}]}
```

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
- JSON ボディが必要な操作で空オブジェクト、`null`、仕様にない項目を送ると `400 Bad Request` になります。
- 書き込み時は、質問詳細の `permissions` とは別にサーバーでも権限を確認します。
- 同じ項目への編集が重なった場合は後から保存した値を採用します。タグは配列全体を 1 項目として扱います。

### データ形式

| 項目 | 仕様 |
| --- | --- |
| ID | 質問・回答・カテゴリの ID は 1 以上 2,147,483,647 以下の正の 32 ビット整数です。レスポンスでは JSON 数値として返します。 |
| 日時 | マイクロ秒精度の UTC の RFC 3339 形式です。投稿時の `createdAt` と `updatedAt` は同じで、本文、タイトル、カテゴリ、タグ、開閉状態が実際に変わったときに `updatedAt` を更新します。 |
| 文字数と空白 | 入力上限はタイトルが 120 文字、本文が 20,000 文字、表示名が 32 文字です。文字数は Unicode コードポイントで数えます。空文字列と Unicode の空白文字だけで構成された値は `400 Bad Request` になります。 |
| 本文 | Markdown 文字列として扱い、改行と空白をそのまま保存します。 |
| カテゴリ | 作成・編集・検索では `GET /api/categories` で取得した ID を `categoryId` に指定します。質問の `category` は `id` と `name` を持つオブジェクトで、既存の未分類の質問では `null` です。 |
| 気になる | `interested` は閲覧者自身が付けているか、`interestCount` は付けている部員の合計人数を表します。 |
| プロフィールと投稿者 | `displayName` と `traqId` を含みます。表示名の初期値は traQ ID です。表示名の重複は許可し、投稿者の識別や権限の照合には traQ ID の表記を使います。 |

### エラー

エラーの詳細は JSON の `message` フィールドに文字列として入ります。

| ステータス | 条件 |
| --- | --- |
| `400 Bad Request` | ID、検索条件、ページ指定、JSON、または入力値が不正 |
| `401 Unauthorized` | 利用者を識別できない。`X-Forwarded-User` がない、または traQ ID の形式でない。 |
| `403 Forbidden` | 識別した利用者が部員に該当しない、または対象の操作権限がない。他人の投稿の編集、質問者以外によるクローズやハートの付与が該当する。 |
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

ローカルで API を直接呼び出すときは、すべての操作に `X-Forwarded-User` で traQ ID を渡します。traQ ID の形式であれば任意の ID を使えます。現行サーバーでは開発用の `mock-admin` に管理者権限があります。

以下は現行の Go サーバー用の例です。移行後は質問作成時の `"category":"日常"` を、カテゴリ一覧で取得した ID を使って `"categoryId":1` のように書き換えます。

```bash
curl -H 'X-Forwarded-User: mock-alice' \
  http://127.0.0.1:8080/api/questions

curl -H 'X-Forwarded-User: mock-alice' -H 'Content-Type: application/json' \
  -d '{"title":"最初の質問","body":"Markdown で質問を書けます。","category":"日常"}' \
  http://127.0.0.1:8080/api/questions
```
