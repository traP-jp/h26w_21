# traP 知恵袋 バックエンド API

API の仕様は [OpenAPI 0.2.0](../openapi/openapi.yaml) で定義しています。フロントエンドの型は `pnpm --dir client run codegen` で生成します。

## 実装状況

Go サーバーと DB は OpenAPI 0.2.0 に対応しています。フロントエンドが使用する API は、[MSW と Go サーバーを切り替えて確認できます](../client/README.md#開発)。

| 機能 | 対応状況 |
| --- | --- |
| 質問・回答 | 画面と MSW は質問・回答の投稿と編集、質問の手動クローズに対応しています。編集とクローズの操作は `permissions.isAuthor` と `permissions.canClose` に応じて表示します。 |
| タグ | 画面と MSW はタグ候補の取得、質問作成時のタグ指定、作成後の専用 `PUT` による更新に対応しています。 |
| 質問一覧 | 画面と MSW は全文検索、カテゴリ・タグ・開閉状態・回答の有無での絞り込み、更新順・新着順・回答数順・気になる順に対応しています。質問者による絞り込みは Go サーバーと MSW のみ、質問者の入力補完とベクトル検索・関連度順は Go サーバーのみ対応しています。 |
| リアクション | 画面と MSW は質問への「気になる」の付与・取り消しに対応しています。質問へのスタンプ、回答へのハート・スタンプの付与と取り消し、traQ スタンプの一覧・画像中継は Go サーバーのみ対応しています。「気になる」を付けた部員の一覧は公開していません。 |
| 自動クローズ・回答通知 | どちらも未実装です。自動クローズは期間と起点、質問者への回答通知は通知方法が決まり次第追加します。 |

カテゴリは Go サーバー、DB、フロントエンド、MSW で共通の 10 種類です。`algorithm`、`CTF`、`Game`、`graphics`、`Kaggle`、`sound`、`SysAd`、`traP`、`univ`、`others` を使い、大文字と小文字を区別します。質問一覧では `category=all` または指定なしで全カテゴリを対象にします。

## 合意事項と設計上の選択

- **分類と検索**　カテゴリは班名に限定せず、「役員会」は設けません。すべての質問にカテゴリが 1 つ必要です。タグは全部員が編集できます。字句による全文検索とベクトル検索を併存させ、どちらもカテゴリ・タグ・質問者・開閉状態・回答の有無での絞り込みと併用できます。
- **質問の開閉**　手動で閉じられるのは質問者だけです。自動クローズも予定しています。クローズ後は再開できません。`closed` でも回答の投稿、質問・回答・タグの編集、リアクションができます。回答の有無は開閉状態とは別に絞り込めます。
- **リアクション**　質問への「気になる」・スタンプ、質問者から回答へのハート、部員から回答へのスタンプを扱います。いずれも付与と取り消しができ、同じ操作を再送しても重複しません。
- **編集と通知**　質問・回答は後から編集できます。編集履歴は残さず、作成日時と更新日時を保持します。質問者への回答通知はサーバーが担い、通知方法に依存する API は設けません。

### 保留事項

- 投稿期間による絞り込み、複数タグの指定。
- サービスの正式名称。
- 自動クローズの期間と起点、お礼コメントとクローズ通知。
- 回答へのグッド、リアクションした人の公開範囲。
- 通知方法・設定・購読、カテゴリマスター、レベル、個人指定、類似質問、「解決済み」などの追加ステータス。

## エンドポイント一覧

| メソッド | パス | 概要 | 成功時 | レスポンス型 |
| --- | --- | --- | --- | --- |
| `GET` | [`/api/tags`](#get-apitags) | 使用中のタグ一覧・入力補完候補を取得する | `200` | `TagList` |
| `GET` | [`/api/authors`](#get-apiauthors) | 質問者の入力補完候補を取得する | `200` | `AuthorList` |
| `GET` | [`/api/stamps`](#get-apistamps) | traQ スタンプの一覧・入力補完候補を取得する | `200` | `StampList` |
| `GET` | [`/api/stamps/{stampId}/image`](#get-apistampsstampidimage) | traQ スタンプの画像を取得する | `200` | 画像バイナリ（`image/*`） |
| `GET` | [`/api/questions`](#get-apiquestions) | 質問を検索する | `200` | `QuestionPage` |
| `POST` | [`/api/questions`](#post-apiquestions) | 質問を投稿する | `201` | `Question` |
| `GET` | [`/api/questions/{questionId}`](#get-apiquestionsquestionid) | 質問詳細と回答を取得する | `200` | `QuestionDetail` |
| `PATCH` | [`/api/questions/{questionId}`](#patch-apiquestionsquestionid) | 自分の質問を編集する | `200` | `Question` |
| `PUT` | [`/api/questions/{questionId}/tags`](#put-apiquestionsquestionidtags) | 質問のタグを置き換える | `200` | `Question` |
| `POST` | [`/api/questions/{questionId}/close`](#post-apiquestionsquestionidclose) | 自分の質問を閉じる | `200` | `ClosedQuestion` |
| `POST` | [`/api/questions/{questionId}/interest`](#post-apiquestionsquestionidinterest) | 自分の「気になる」を付ける | `200` | `QuestionReactions` |
| `DELETE` | [`/api/questions/{questionId}/interest`](#delete-apiquestionsquestionidinterest) | 自分の「気になる」を外す | `200` | `QuestionReactions` |
| `POST` | [`/api/questions/{questionId}/stamps/{stampId}`](#post-apiquestionsquestionidstampsstampid) | 質問にスタンプを付ける | `200` | `QuestionReactions` |
| `DELETE` | [`/api/questions/{questionId}/stamps/{stampId}`](#delete-apiquestionsquestionidstampsstampid) | 質問に自分が付けたスタンプを取り消す | `200` | `QuestionReactions` |
| `POST` | [`/api/questions/{questionId}/answers`](#post-apiquestionsquestionidanswers) | 質問に回答を投稿する | `201` | `Answer` |
| `PATCH` | [`/api/answers/{answerId}`](#patch-apianswersanswerid) | 自分の回答を編集する | `200` | `Answer` |
| `POST` | [`/api/answers/{answerId}/heart`](#post-apianswersansweridheart) | 質問者が回答にハートを付ける | `200` | `AnswerReactions` |
| `DELETE` | [`/api/answers/{answerId}/heart`](#delete-apianswersansweridheart) | 質問者が回答のハートを取り消す | `200` | `AnswerReactions` |
| `POST` | [`/api/answers/{answerId}/stamps/{stampId}`](#post-apianswersansweridstampsstampid) | 回答にスタンプを付ける | `200` | `AnswerReactions` |
| `DELETE` | [`/api/answers/{answerId}/stamps/{stampId}`](#delete-apianswersansweridstampsstampid) | 回答に自分が付けたスタンプを取り消す | `200` | `AnswerReactions` |
| `GET` | [`/api/me`](#get-apime) | 自分のプロフィールを取得する | `200` | `MemberProfile` |
| `PATCH` | [`/api/me`](#patch-apime) | 自分の表示名を変更する | `200` | `MemberProfile` |

## API リファレンス

### 入力補完の共通仕様

タグ名と質問者名の候補は、`query` の前後の空白を除き、部分一致で探します。照合時は大文字と小文字、ひらがなとカタカナ、全角と半角を区別せず、濁点・半濁点・アクセントは区別します。途中の空白では分割せず、先頭の `#` や `@` などの記号も自動除去せずそのまま照合します。記号を含めても `400` にはなりません。候補を選択した後の質問一覧では、元の表記で完全一致の絞り込みを行います。

- `query` は前後の空白を含め 1〜32 文字です。質問者の補完では必須です。
- `limit` は 1〜50 の整数です。`query` がある場合は既定で 10 件まで返します。
- 空文字、空白だけの入力、同じパラメータの複数指定、範囲外の値は `400` です。該当なしなら `200` で `{"items":[]}` を返します。

### `GET /api/tags`

質問に付いているタグを重複なく、タグ名の昇順（Unicode コードポイント順、大文字と小文字を区別）で `TagList` として返します。引数なしでは全件、`limit` だけを指定すると先頭から指定件数まで返します。未登録の名前も投稿時や編集時に指定できます。

補完時は表示用の `#` を除いて `GET /api/tags?query=vu` のように指定します。次の例で Vue を選択したら `GET /api/questions?tag=Vue` で絞り込みます。

```json
{"items":["Vue","Vuetify"]}
```

タグ名は 1〜32 文字で、大文字と小文字を区別します。表示用の先頭の `#`、前後の空白、改行を含めません。質問ごとに指定できるタグは 50 件までで、上限超過や同じタグの重複は `400` です。この上限はタグ一覧の総数には適用しません。

### `GET /api/authors`

質問の開閉を問わず、質問を投稿した部員の traQ ID（先頭の `@` を除く）と現在の表示名を検索します。回答だけを投稿した部員は含めません。traQ ID ごとに 1 件にまとめ、ID の Unicode コードポイント昇順で `AuthorList` として返します。

`GET /api/authors?query=ali&limit=5` の例です。表示名が同じ場合も ID で区別できます。

```json
{"items":[{"traqId":"alice","displayName":"Alice"},{"traqId":"alice2","displayName":"Alice"}]}
```

先頭の候補を選んだ場合は `GET /api/questions?author=alice` で絞り込みます。

### `GET /api/stamps`

traQ に登録されているスタンプの一覧または入力補完候補を取得します。スタンプ画像は [`GET /api/stamps/{stampId}/image`](#get-apistampsstampidimage) で取得します。

#### クエリパラメータ

| パラメータ | 既定値 | 内容 |
| --- | --- | --- |
| `query` | 指定なし | スタンプ名の一部。前後の空白を含め 1 文字以上 32 文字以下で、前後の空白を除いて照合する。空文字や空白のみは `400` になる。先頭の `:` などの記号は除去せずそのまま照合する。 |
| `match` | `partial` | `query` 指定時のみ有効。`prefix` は前方一致のみ、`partial` は部分一致を返す。`query` を省略して `match` を指定した場合や未定義の値は `400` になる。 |
| `limit` | `query` 指定時は `10`、省略時は無制限 | 1 以上 50 以下の整数。空文字、範囲外の値、複数指定は `400` になる。 |

#### レスポンス

成功時は `200 OK` で `items` 配列を含む `StampList` を返します。該当なしの場合は空配列です。

| 項目 | 内容 |
| --- | --- |
| `id` | traQ のスタンプ ID。小文字の UUID で返す。 |
| `name` | traQ 上のスタンプ名。前後のコロンは含まない。 |

```json
{"items":[{"id":"56bc4c03-1650-4c1a-8db3-879cf11c14be","name":"thumbsup"}]}
```

#### 補足

- 照合時は大文字と小文字を区別しません。
- `query` を省略した場合は `name` の Unicode コードポイント昇順、同順位は `id` 昇順で返します。
- `match=prefix` の場合は前方一致する候補を `name` 昇順で返します。
- `match=partial` の場合は完全一致、前方一致、部分一致の優先順で並べ、同じ優先度内は `name` 昇順で返します。
- スタンプの種別やカテゴリによる絞り込みパラメータは設けません。
- スタンプ一覧はサーバー側で一定時間キャッシュします。traQ で新規追加されたスタンプの反映には数分程度の遅延が生じることがあります。
- スタンプ連携が無効な場合や、キャッシュ未取得の状態で traQ API に接続できない場合は `503 Service Unavailable` を返します。

### `GET /api/stamps/{stampId}/image`

指定したスタンプ ID の画像バイナリを traQ から中継して返します。

#### レスポンス

成功時は `200 OK` で画像バイナリ（`image/*`）と `Content-Type` を返します。ブラウザーキャッシュを有効にするため `Cache-Control: private, max-age=86400` を付与します。

#### 補足

- `stampId` がハイフン付き 36 文字の UUID 形式でない場合は `400 Bad Request` を返します。大文字は小文字に正規化して扱います。
- 対象のスタンプが traQ に存在しない場合は `404 Not Found` を返します。
- スタンプ連携が無効な場合や、traQ API に接続できない場合は `503 Service Unavailable` を返します。

### `GET /api/questions`

指定した条件をすべて満たす質問を返します。各パラメータは任意です。同じパラメータの複数指定、空文字、不正な値は `400` です。

| パラメータ | 既定値 | 内容 |
| --- | --- | --- |
| `fullText` | 指定なし | タイトル・質問本文・回答本文を字句で AND 検索する。`vectorQuery` とは同時に指定できない。 |
| `vectorQuery` | 指定なし | タイトル・質問本文・回答本文を意味的な近さでベクトル検索する。`fullText` とは同時に指定できない。 |
| `author` | 指定なし | 質問者の traQ ID と大文字・小文字を区別して完全一致 |
| `category` | 指定なし | カテゴリ名の完全一致で絞り込み。`all` または省略で全カテゴリ。未定義の値は `400` |
| `tag` | 指定なし | 指定したタグが付いた質問。大文字と小文字を区別して完全一致 |
| `status` | 指定なし | `open` は受付中、`closed` はクローズ済み。省略時は両方 |
| `unanswered` | 指定なし | `true` は回答が 0 件、`false` は 1 件以上。省略時は回答数を問わない。小文字の `true` と `false` のみ受け付け、`1`、`0`、`TRUE` などは `400` |
| `page` | `1` | 1 以上の整数 |
| `pageSize` | `20` | 1 以上 100 以下の整数 |
| `sort` | `newest` または `relevance` | `newest` は新着順、`updated` は最終更新順、`interest` は気になる順、`answers` は回答数順、`relevance` はベクトル検索の関連度順。省略時は `vectorQuery` 指定時のみ `relevance`、それ以外は `newest` になる。`vectorQuery` なしで `relevance` を指定すると `400` になる。 |

#### 全文検索、ベクトル検索、質問者の絞り込み

`fullText` はタイトル・質問本文・回答本文を対象に字句検索します。検索文字列は前後の空白を含めて 500 文字までで、空白だけの指定は `400` です。照合時は前後の空白を除き、半角・全角スペースなどの連続する空白文字で区切ります。大文字と小文字、ひらがなとカタカナ、全角と半角を区別せず、濁点・半濁点・アクセントは区別したうえで、すべての語がそれぞれ検索対象のいずれかに部分一致する質問を返します。

`vectorQuery` はタイトル・質問本文・回答本文を対象に意味的な近さで検索します。検索文字列は前後の空白を含めて 500 文字までで、空白だけの指定は `400` です。前後の空白を除いた文字列を分割せずに検索クエリとして使います。

ベクトル検索では、質問本体と各回答をそれぞれ評価し、同じ質問に属する中で最も高い類似度をその質問のスコアとして使います。一定の類似度を満たす質問のみを結果と `total` に含め、複数の回答が一致しても質問を 1 件として集計します。質問のタイトルと本文を合わせた文字列や、各回答の本文が 8,192 文字を超える場合は先頭 8,192 文字までが検索対象になります。

レスポンスの形式は通常の一覧と同じ `QuestionPage` であり、各項目に類似度スコアや一致箇所は含めません。`sort=relevance` は純粋な類似度の降順で並べ、「気になる」数などによる重み付けは行いません。

質問や回答の投稿および編集は、ベクトル検索が利用できない状態でも通常どおり成功します。投稿や本文編集の直後はベクトル検索への反映までわずかな遅延が生じ、反映前の投稿はベクトル検索に一致しません。ベクトル検索が未設定または一時障害の場合は `503` を返します。

`fullText` と `vectorQuery` は同時に指定できません。両方指定すると `400` です。

全文検索では、同じ質問の本文と回答、または別々の回答に語が分かれていても一致します。複数の回答に一致しても、質問を 1 件として `total` を集計し、ページを分けます。

`fullText` と `vectorQuery` はカテゴリ名・タグ名・投稿者情報を検索しません。`category`、`tag`、`author`、`status`、`unanswered` はどちらの検索とも併用でき、単独でも指定できます。

`author` には質問者の traQ ID を半角英数字・ハイフン・アンダースコアの 1〜32 文字で指定します。表示名や回答者の ID は照合しません。`@alice` のように先頭に `@` を付けると `400` です。形式が正しくても該当する質問がなければ `200` で `items: []`、`total: 0` を返します。

#### 検索例

- 「Vue 型」でも「Vue　型」でも、タイトルが「Vue の型定義」の質問に一致します。
- `GET /api/questions?fullText=Vue%20TypeScript` は、質問本文に「Vue」、回答本文に「TypeScript」がある質問にも一致します。
- `GET /api/questions?author=alice` は、質問者の traQ ID が `alice` の質問だけを返します。
- `GET /api/questions?fullText=vue&author=alice&category=SysAd&tag=TypeScript&sort=updated` は、すべての条件を満たす質問を最終更新順に返します。
- `GET /api/questions?vectorQuery=%E3%83%86%E3%82%B9%E3%83%88%E3%82%B3%E3%83%B3%E3%83%86%E3%83%8A%E3%81%AE%E5%85%B1%E6%9C%89` は、質問と回答の意味的な近さで検索し、関連度順に返します。
- `GET /api/questions?vectorQuery=%E3%83%86%E3%82%B9%E3%83%88&category=SysAd&sort=newest` は、SysAd カテゴリの質問をベクトル検索し、新着順に返します。
- `GET /api/questions?status=open&unanswered=true` は未回答タブの条件です。`unanswered=true` だけなら、回答がないまま閉じた質問も含みます。
- `GET /api/questions?status=open&sort=answers` は受付中の質問を回答数が多い順に返します。

#### 並び順と日時

絞り込み後、指定したキーの降順に並べてからページを分けます。`newest` は `createdAt`、`updated` は `lastActivityAt`、`interest` は `interestCount`、`answers` は `answerCount`、`relevance` はベクトル検索の類似度を使います。同順位の場合は作成日時が新しい質問を優先し、作成日時も同じなら質問 ID が大きい順に返します。

質問作成時は `updatedAt` と `lastActivityAt` がどちらも `createdAt` と同じです。その後の更新規則は次のとおりです。

| 操作 | 質問の `updatedAt` | 質問の `lastActivityAt` |
| --- | --- | --- |
| 質問のタイトル・本文の変更 | 更新 | 更新 |
| カテゴリのみの変更 | 更新 | 維持 |
| 回答の投稿・本文変更 | 維持 | 更新 |
| タグの追加・削除・並べ替え | 更新 | 維持 |
| 手動・自動クローズ（`open` → `closed`） | 更新 | 維持 |
| 「気になる」・ハート・スタンプの付与と取り消し、内容が変わらない再送 | 維持 | 維持 |

クローズ後も同じ規則を適用します。例えば、閉じた質問に回答すると `answerCount` が 1 増え、質問の `lastActivityAt` が更新されます。`status` は `closed` のままで、質問の `updatedAt` も変わりません。

#### レスポンス

成功時は `200` で `QuestionPage` を返します。

| レスポンス | 内容 |
| --- | --- |
| `items` | `QuestionListItem` の配列。各要素は `id`、`title`、`status`、`category`、`tags`、`answerCount`、`author`、`createdAt`、`updatedAt`、`lastActivityAt`、`interested`、`interestCount` を含む。スタンプ（`stamps`）は一覧には含めず、`Question` を返す各エンドポイント（投稿・詳細・編集・タグ置換・クローズ）に含める |
| `page`、`pageSize` | ページ番号と 1 ページの件数 |
| `total` | 検索条件に一致した質問の総数。ページ分割前に集計 |
| `unansweredCount` | 全体の未回答件数。検索条件やページにかかわらず、`status=open` かつ `answerCount` が 0 の質問を集計 |

該当なし、または最終ページを超えた場合も `200` で空の `items` とページ情報・件数を返します。

### `POST /api/questions`

`Category` に定義されたカテゴリ名を `category` に指定します。

| 項目 | 必須 | 入力と送信値 |
| --- | --- | --- |
| `title` | 必須 | 空白以外を含む 120 文字以内のタイトル |
| `body` | 必須 | 空白以外を含む 20,000 文字以内の Markdown 本文 |
| `category` | 必須 | `Category` に定義された名前を 1 つ指定。`all` は指定不可 |
| `tags` | 任意 | 表示用の先頭の `#` と前後の空白を除き、重複を取り除いた配列。1 件 32 文字、合計 50 件まで。指定順を保持し、省略時は `[]` として扱う |

```json
{"title":"Vue の型定義について","body":"型を共有する方法を教えてください。","category":"SysAd","tags":["Vue","TypeScript"]}
```

成功すると `201` で、一覧の項目に `body` と `stamps` を加えた `Question` を返します。初期状態は `open`、`answerCount` と `interestCount` は 0、`stamps` は `[]` で、`createdAt`、`updatedAt`、`lastActivityAt` は同じです。

投稿後は返された `id` で詳細画面に移動します。再送すると別の質問が作成されるため、画面遷移に失敗した場合は遷移だけを再試行します。

### `GET /api/questions/{questionId}`

`Question` に `permissions` と `answers`（`AnswerDetail` の配列）を加えた `QuestionDetail` を返します。各回答は `Answer` にその回答の `permissions` を加えたものです。クローズ後の回答も含め、作成日時、回答 ID の順に昇順で全件を返します。回答がない場合は空配列です。

画面では次の 4 区分で操作を表示します。全部員が行える操作には個別のフラグを設けません。サーバーは各操作の実行時に権限を検査します。

| 操作できる部員 | 判定に使う項目 | 操作 |
| --- | --- | --- |
| 質問者本人 | `permissions.isAuthor` | 質問のタイトル・本文・カテゴリの編集、自己回答を含む各回答へのハートの付与・取り消し |
| その回答の投稿者本人 | `answers[].permissions.isAuthor` | その回答の本文の編集 |
| 質問者本人かつ質問が `open` | `permissions.canClose` | 質問のクローズ |
| 全部員 | 判定不要 | 回答の投稿、タグの編集、「気になる」・スタンプの付与と取り消し |

例えば、質問者が他の部員の回答を見る場合、質問の `isAuthor` は `true`、その回答の `isAuthor` は `false` です。ハートを付けられますが、回答本文は編集できません。クローズすると質問者の `canClose` だけが `false` に変わります。

### `PATCH /api/questions/{questionId}`

質問者本人が `title`、`body`、`category` のうち 1 つ以上を指定します。選択できないカテゴリ、`tags` や `status` の混入は `400` です。指定された項目だけを更新し、保存した `Question` を返します。カテゴリだけが変わった場合は `updatedAt` のみ、タイトルまたは本文も変わった場合は `lastActivityAt` も更新します。

### `PUT /api/questions/{questionId}/tags`

質問者以外の部員もタグを編集できます。`{"tags":["Vue","TypeScript"]}` で指定順に全件を置き換え、`{"tags":[]}` ですべて外します。保存した `Question` を返します。順序だけの変更も `updatedAt` を更新し、同じ配列の再送では維持します。タグを編集しても `lastActivityAt` は変わりません。

### `POST /api/questions/{questionId}/close`

質問者本人がボディなしで実行します。本人以外は管理者でも `403` です。自動クローズとの競合や再送で既に閉じている場合も、本人には `updatedAt` と `lastActivityAt` を維持したまま `200` で `ClosedQuestion` を返します。

`ClosedQuestion` は `Question` に操作後の `permissions` を加えたものです。質問者本人だけが実行できるため、`status` は `closed`、`permissions` は `{"isAuthor":true,"canClose":false}` です。画面は取得済みの `answers` を保持したまま質問本体と権限を更新し、詳細を再取得せずに「質問を閉じる」を非表示にできます。`open` から `closed` に変わったときは、手動・自動とも `updatedAt` のみを更新し、`lastActivityAt` は維持します。

サーバーは別途、期限に達した質問を自動で閉じます。手動・自動とも `open` から `closed` への一方向です。再質問するときは元の質問を本文で引用し、新しい質問を投稿します。

### `POST /api/questions/{questionId}/interest`

質問に自分の「気になる」を付けます。質問者本人も操作でき、閉じた質問にも付けられます。

#### パスパラメータ

| 項目 | 内容 |
| --- | --- |
| `questionId` | 質問 ID |

#### レスポンス

成功時は `200 OK` で操作後の `QuestionReactions` を返します。

| 項目 | 内容 |
| --- | --- |
| `interested` | 操作後に閲覧者自身が「気になる」を付けているか |
| `interestCount` | 操作後に「気になる」を付けている部員の合計人数 |
| `stamps` | 操作後に質問に付いているスタンプの一覧（`StampReaction` の配列） |

#### 補足

- リクエストボディなしで送ります。
- 既に付けている状態で再送しても、「気になる」は部員ごとに 1 つまでで、`200 OK` と操作後の `QuestionReactions` を返します。スタンプには影響しません。
- 質問が存在しない場合は `404 Not Found` を返します。

### `DELETE /api/questions/{questionId}/interest`

質問に付けた自分の「気になる」を外します。質問者本人も操作でき、閉じた質問からも外せます。

#### パスパラメータ

| 項目 | 内容 |
| --- | --- |
| `questionId` | 質問 ID |

#### レスポンス

成功時は `200 OK` で操作後の `QuestionReactions` を返します。

| 項目 | 内容 |
| --- | --- |
| `interested` | 操作後に閲覧者自身が「気になる」を付けているか |
| `interestCount` | 操作後に「気になる」を付けている部員の合計人数 |
| `stamps` | 操作後に質問に付いているスタンプの一覧（`StampReaction` の配列） |

#### 補足

- リクエストボディなしで送ります。
- 付けていない状態で送っても、`200 OK` と操作後の `QuestionReactions` を返します。スタンプには影響しません。
- 質問が存在しない場合は `404 Not Found` を返します。

### `POST /api/questions/{questionId}/stamps/{stampId}`

同じ部員が同じ質問に複数種類の traQ スタンプを付けられます。1 回のリクエストで 1 種類を指定します。質問者本人も操作でき、閉じた質問にも付けられます。サーバーは `stampId` が traQ に存在するスタンプかを確認し、存在しなければ `404 Not Found` を返します。同じ `stampId` を再送しても人数は増えず、`200` で対象の `stamped` が `true` の `QuestionReactions` を返します。他のスタンプや「気になる」は変わりません。

キャッシュ未取得の状態で traQ API に接続できない場合は `503 Service Unavailable` を返します。なお、traQ で新規追加された直後のスタンプは、サーバー側のスタンプ一覧キャッシュの再取得間隔により一時的に `404 Not Found` になることがあります。

### `DELETE /api/questions/{questionId}/stamps/{stampId}`

指定したスタンプの自分の分だけを取り消し、操作後の `QuestionReactions` を返します。自分が付けていない場合も `200` を返します。traQ 側で後から削除されたスタンプでも取り消せるよう、削除時は traQ への存在確認を行いません。他の部員のスタンプ、他の種類のスタンプ、「気になる」には影響しません。

| 取り消し前の状態 | 操作後の `stamps` |
| --- | --- |
| 自分と他の部員が付けている | 対象の `count` が 1 減り、`stamped` は `false` になる |
| 自分だけが付けている | 対象の要素を配列から除く。残りがなければ `[]` を返す |
| 自分は付けていない | 変化なし |

スタンプの付与・取り消しはどちらもボディ不要です。サーバーは `stampId` がハイフン付き 36 文字の UUID 形式か検証し、不正な形式なら `400` を返します。大文字は小文字に正規化します。

### 質問へのリアクションのレスポンス

「気になる」とスタンプの付与・取り消しでは、操作後の `QuestionReactions` を返します。

```json
{
  "interested": true,
  "interestCount": 3,
  "stamps": [
    {"stampId":"56bc4c03-1650-4c1a-8db3-879cf11c14be","count":2,"stamped":true,"createdAt":"2026-12-15T01:05:00.000000Z"}
  ]
}
```

`stamps` の各要素（`StampReaction`）はスタンプ ID ごとに集計し、`createdAt` の昇順、同時刻なら `stampId` の昇順で返します。`count` はそのスタンプを付けている人数（1 以上）、`stamped` は閲覧者自身が付けているかどうかを表します。最初に付けた人が取り消しても、1 人以上残っている間は `createdAt` と表示順を維持します。全員が取り消した後に付け直すと、その時点が新しい `createdAt` になります。

### `POST /api/questions/{questionId}/answers`

`body` を指定して投稿します。クローズ後も質問者を含む全部員が回答でき、同じ部員でも成功したリクエストごとに別の回答を作成します。質問者への回答通知は未実装です。

`201` で `id`、`questionId`、`body`、`author`、`createdAt`、`updatedAt`、`reactions` を含む `Answer` を返します。最初の `reactions` は `{"hearted":false,"stamps":[]}` です。

### `PATCH /api/answers/{answerId}`

クローズ後も回答者本人が `body` を更新でき、保存した `Answer` を返します。本文が変わった場合は回答の `updatedAt` と質問の `lastActivityAt` を更新します。

### `POST /api/answers/{answerId}/heart`

質問者だけが自分の質問に付いた回答にハートを付けられます。質問者自身が投稿した回答も対象です。ボディは不要です。既に付いている場合も `200` で `hearted: true` の `AnswerReactions` を返します。

### `DELETE /api/answers/{answerId}/heart`

質問者だけが回答のハートを取り消せます。ボディは不要です。ハートが付いていない場合も `200` で `hearted: false` の `AnswerReactions` を返します。スタンプはそのまま残ります。

質問の `permissions.isAuthor` が `true` のとき、各回答の `reactions.hearted` が `true` なら取り消し、`false` なら付与を表示します。

### `POST /api/answers/{answerId}/stamps/{stampId}`

同じ部員が同じ回答に複数種類の traQ スタンプを付けられます。1 回のリクエストで 1 種類を指定します。サーバーは `stampId` が traQ に存在するスタンプかを確認し、存在しなければ `404 Not Found` を返します。同じ `stampId` を再送しても人数は増えず、`200` で対象の `stamped` が `true` の `AnswerReactions` を返します。他のスタンプやハートは変わりません。

キャッシュ未取得の状態で traQ API に接続できない場合は `503 Service Unavailable` を返します。なお、traQ で新規追加された直後のスタンプは、サーバー側のスタンプ一覧キャッシュの再取得間隔により一時的に `404 Not Found` になることがあります。

### `DELETE /api/answers/{answerId}/stamps/{stampId}`

指定したスタンプの自分の分だけを取り消し、操作後の `AnswerReactions` を返します。自分が付けていない場合も `200` を返します。traQ 側で後から削除されたスタンプでも取り消せるよう、削除時は traQ への存在確認を行いません。他の部員のスタンプ、他の種類のスタンプ、ハートには影響しません。

| 取り消し前の状態 | 操作後の `stamps` |
| --- | --- |
| 自分と他の部員が付けている | 対象の `count` が 1 減り、`stamped` は `false` になる |
| 自分だけが付けている | 対象の要素を配列から除く。残りがなければ `[]` を返す |
| 自分は付けていない | 変化なし |

スタンプの付与・取り消しはどちらもボディ不要です。サーバーは `stampId` がハイフン付き 36 文字の UUID 形式か検証し、不正な形式なら `400` を返します。大文字は小文字に正規化します。

### 回答へのリアクションのレスポンス

ハートとスタンプの付与・取り消しでは、操作後の `AnswerReactions` を返します。`hearted` は質問者によるハートの有無、`count` はそのスタンプを付けている人数、`stamped` は閲覧者自身が付けているかどうかを表します。

次の例では閲覧者が 2 種類のスタンプを付けています。1 つ目を取り消すと、その `count` は 1、`stamped` は `false` になります。2 つ目は変わりません。

```json
{
  "hearted": true,
  "stamps": [
    {"stampId":"56bc4c03-1650-4c1a-8db3-879cf11c14be","count":2,"stamped":true,"createdAt":"2026-12-15T01:05:00.000000Z"},
    {"stampId":"c502c794-b5d3-4816-a5a1-1584a32c2102","count":1,"stamped":true,"createdAt":"2026-12-15T01:06:00.000000Z"}
  ]
}
```

`stamps` はスタンプ ID ごとに集計し、`createdAt` の昇順、同時刻なら `stampId` の昇順で返します。最初に付けた人が取り消しても、1 人以上残っている間は `createdAt` と表示順を維持します。全員が取り消した後に付け直すと、その時点が新しい `createdAt` になります。

### `GET /api/me`

自分のプロフィールを取得します。

#### レスポンス

成功時は `200 OK` で `MemberProfile` を返します。含まれる項目は `displayName` と `traqId` です。

#### 補足

- 表示名の初期値は traQ ID です。

### `PATCH /api/me`

自分の表示名を変更します。

#### リクエストボディ

| 項目 | 必須 | 内容 |
| --- | --- | --- |
| `displayName` | 必須 | 表示名。1 文字以上 32 文字以下で、空白のみ不可。 |

#### レスポンス

成功時は `200 OK` で更新後の `MemberProfile` を返します。含まれる項目は `displayName` と `traqId` です。

#### 補足

- 本人が知恵袋で表示名を変更すると、過去の投稿にも現在の表示名が反映されます。
- 表示名の重複は許可されます。投稿者の識別や権限の照合には traQ ID の表記を使います。

## 共通仕様

### リクエストとレスポンス

- リクエストボディがある操作では、JSON のボディと `Content-Type: application/json` ヘッダーを送ります。
- レスポンスは原則 JSON で、各 API に示すオブジェクトが最上位に入ります。`GET /api/stamps/{stampId}/image` の成功時のみ画像バイナリを返します。
- JSON ボディが必要な操作で空オブジェクト、`null`、仕様にない項目を送ると `400 Bad Request` になります。
- 仕様にないクエリパラメータは無視されます。
- サーバーは書き込み時に部員資格を確認し、本人に限る操作では認証済みの traQ ID を対象の投稿者と照合します。
- 同じ項目への編集が重なった場合は後から保存した値を採用します。タグは配列全体を 1 項目として扱います。

### データ形式

| 項目 | 仕様 |
| --- | --- |
| ID | 質問・回答の ID は 1 以上 2,147,483,647 以下の正の 32 ビット整数です。レスポンスでは JSON 数値として返します。 |
| 日時 | マイクロ秒精度の UTC の RFC 3339 形式です。投稿時の `createdAt` と `updatedAt` は同じです。質問の更新規則は [並び順と日時](#並び順と日時) を参照してください。回答は本文が変わったときに `updatedAt` を更新します。 |
| 文字数と空白 | 入力上限はタイトルが 120 文字、本文が 20,000 文字、表示名が 32 文字、タグが 32 文字、`fullText` と `vectorQuery` が 500 文字、`author` が 32 文字、入力補完の `query` が 32 文字です。文字数は Unicode コードポイントで数えます。空文字列と Unicode の空白文字だけで構成された値は `400 Bad Request` になります。 |
| 本文 | Markdown 文字列として扱い、改行と空白をそのまま保存します。 |
| カテゴリ | 質問の `category` は必須の文字列です。作成・編集・検索・レスポンスで同じ `Category` enum を使います。検索専用の `all` を作成・編集で指定すると `400` です。 |
| 気になる | `interested` は閲覧者自身が付けているか、`interestCount` は付けている部員の合計人数を表します。 |
| プロフィールと投稿者 | `displayName` と `traqId` を含みます。表示名の初期値は traQ ID です。表示名の重複は許可し、投稿者の識別や権限の照合には traQ ID の表記を使います。 |

### エラー

エラーの詳細は JSON の `message` フィールドに文字列として入ります。

| ステータス | 条件 |
| --- | --- |
| `400 Bad Request` | ID、検索条件、ページ指定、JSON、または入力値が不正 |
| `401 Unauthorized` | 利用者を識別できない。`X-Forwarded-User` がない、または traQ ID の形式でない。 |
| `403 Forbidden` | 識別した利用者が部員に該当しない、または対象の操作権限がない。他人の投稿の編集、質問者以外によるクローズやハートの付与・取り消しが該当する。 |
| `404 Not Found` | 指定された質問、回答、またはスタンプが存在しない |
| `413 Request Entity Too Large` | リクエストボディが 1 MiB を超えている |
| `500 Internal Server Error` | サーバーで予期しない障害が発生した |
| `503 Service Unavailable` | ベクトル検索やスタンプ連携が未設定、または一時的に利用できない |

## ローカル開発での利用

ブラウザーからは Vite の開発用プロキシを通して同じオリジンの `/api` を呼び出します。プロキシが認証ヘッダーを自動で付けます。[クライアントの起動手順](../client/README.md)

バックエンドの起動は、リポジトリのルートから `mise run server` を実行します。起動すると `http://127.0.0.1:8080` で API を呼び出せます。[サーバーの起動手順](../server/README.md)

既定ではベクトル検索の接続先が未設定のため、`vectorQuery` を指定すると `503` を返します。ローカルでベクトル検索の動作を確認する場合は、次の環境変数を設定してバックエンドを起動します。

| 環境変数 | 内容 |
| --- | --- |
| `EMBEDDING_PROVIDER` | `fake` を指定すると外部 API を使わずローカル用の簡易ベクトル生成で動作する。`http` または省略時は `EMBEDDING_API_BASE_URL` の設定に従う。 |
| `EMBEDDING_API_BASE_URL` | 外部のテキスト埋め込み API を使う場合のベース URL |
| `EMBEDDING_API_KEY` | 外部のテキスト埋め込み API の認証キー |
| `VECTOR_SEARCH_MIN_SCORE` | ベクトル検索で一致とみなす類似度の下限値。`-1` から `1` の数値で指定し、省略時は `0.4` になる。 |

スタンプ連携は既定で traQ BOT トークンを要求し、未設定のまま起動するとエラーになります。ローカルでトークンを用意せずに起動する場合は `TRAQ_STAMP_PROVIDER=fake` または `disabled` を指定します。

| 環境変数 | 内容 |
| --- | --- |
| `TRAQ_STAMP_PROVIDER` | 既定は `traq`。`fake` を指定するとローカル開発用の固定ダミースタンプとダミー PNG 画像を返す。`disabled` を指定するとスタンプ連携を無効化し、`GET /api/stamps` と `GET /api/stamps/{stampId}/image` は `503`、スタンプ付与時の存在確認はスキップする。 |
| `TRAQ_BOT_ACCESS_TOKEN` | `TRAQ_STAMP_PROVIDER` が `traq` または省略時に必須となる traQ BOT のアクセストークン |
| `TRAQ_API_BASE_URL` | traQ API のベース URL。省略時は `https://q.trap.jp/api/v3` になる。 |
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
  -d '{"title":"最初の質問","body":"Markdown で質問を書けます。","category":"SysAd"}' \
  http://127.0.0.1:8080/api/questions
```
