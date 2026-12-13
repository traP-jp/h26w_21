# バックエンド API 設計

この文書は、traP 知恵袋の最小版に向けた設計メモです。

## 決まったこと

- 最小版の完成条件は、開発環境で質問の投稿と閲覧、回答の投稿、質問と回答の編集、質問を閉じる操作と再開、表示名の変更が動き、サーバーを再起動しても質問と回答の記録を読み返せること。実際の部員認証は部内公開までに統合する。
- 部内公開時は、質問と回答の閲覧・投稿を部員に限る。投稿の所有者と管理者の識別には traQ ID を使い、閲覧時は現在の表示名と traQ ID を表示する。[閲覧範囲と投稿者名の ADR](adr/0001-member-only-visibility.md) · [部員の識別子の ADR](adr/0004-use-traq-id-for-member-identity.md)
- 表示名は知恵袋のプロフィールとして保持し、traQ ID を初期値とする。本人が知恵袋で変更すると、過去の投稿にも現在の表示名を使う。[表示名の管理元の ADR](adr/0003-app-owned-display-name.md)
- ローカル開発専用の設定で、複数のモック部員を切り替えられるようにする。サーバーがリクエストの利用者を特定し、管理者はサーバー設定に traQ ID を列挙して指定する。
- 新着一覧はすべての質問を対象とし、開いているか閉じているかを表示する。ページ番号方式でページ分割し、総件数を返す。
- 質問ごとの URL で開ける詳細を用意し、最小版では回答を作成日時の古い順に全件返す。回答が増えたときはページ分割を再検討する。
- 質問ではタイトルと本文を必須とする。質問と回答の本文は Markdown として扱う。
- 同じ部員が一つの質問に複数の回答を投稿できる。質問者も自分の質問に回答できる。
- 質問者は自分の質問を、回答者は自分の回答を編集できる。投稿の記録には最新の内容と最終更新日時を保存し、同じ項目が続けて保存された場合はサーバーで後から保存された値を採用する。
- 質問者と管理者は、誰が閉じたかにかかわらず質問を閉じたり再開したりできる。質問を閉じても記録を保持し、閲覧、回答の投稿、本人による編集を許可する。質問の取り下げと投稿の削除は最小版の範囲外とする。[質問を閉じる操作の ADR](adr/0002-question-status-allows-contributions.md)

## traQ の識別子

traQ ID は入会時に設定する固有かつ固定のアカウント名で、traQ API の `User.name` に当たる。`User.id` は traQ のユーザー UUID で、`User.displayName` は本人が変更できる traQ 上の表示名を表す。[traP 入会の手引き](https://trap.jp/post/2835/#注意事項) · [traQ API の User スキーマ](https://github.com/traPtitech/traQ/blob/master/docs/v3-api.yaml#L5341-L5358) · [ユーザー登録時の重複エラー](https://github.com/traPtitech/traQ/blob/master/docs/v3-api.yaml#L1983-L2018) · [本人によるプロフィール変更のスキーマ](https://github.com/traPtitech/traQ/blob/master/docs/v3-api.yaml#L6049-L6072)

traQ の OIDC UserInfo では、`sub` がユーザー UUID、`preferred_username` が traQ ID、`traq.display_name` が traQ 上の表示名に対応する。[traQ API の OIDCUserInfo スキーマ](https://github.com/traPtitech/traQ/blob/master/docs/v3-api.yaml#L5749-L5813)

## ローカル開発の認証案

- 春ハッカソンの shaQ は NeoShowcase の認証を採用した。1-Monthon の leaQ では、ユーザー名のヘッダーを付加する開発用プロキシを使い、公開環境からのリクエストをローカルで再現した。部内アンケートの anke-to も認証済み ID の受け渡しに `X-Forwarded-User` を使う。[shaQ の開発記事](https://trap.jp/post/2985/#hachimitsu) · [leaQ の認証設計](https://trap.jp/post/2363/#認証) · [anke-to の開発手順](https://github.com/traPtitech/anke-to#サーバーサイド)
- rucQ はローカルで traQ も起動し、`.env` の `RUCQ_USER` から利用者を切り替える。[rucQ の開発手順](https://github.com/traPtitech/rucQ#開発環境の立ち上げ)
- 知恵袋では、Vite の開発用プロキシが `/api` をローカルのバックエンドに転送し、`X-Forwarded-User` を開発設定で選んだモック部員の traQ ID に上書きする案とする。利用者はプロキシの起動設定で切り替える。バックエンドでは、既存の認証ミドルウェアと同じヘッダーを読む。[Vite のプロキシ設定](https://vite.dev/config/server-options#server-proxy) · [既存の認証ミドルウェア](../server/internal/middleware/authx/authx.go)
- 公開時にヘッダー方式を使う場合、API への経路を認証済みの traQ ID を設定する信頼済みプロキシに限定する。部員認証との接続は部内公開までに行う。

## エンドポイント案

| メソッド | パス | 操作 | 成功時の応答 |
| --- | --- | --- | --- |
| `GET` | `/api/me` | 自分のプロフィールを取得する | `200` とプロフィール |
| `PATCH` | `/api/me` | 自分の表示名を変更する | `200` とプロフィール |
| `GET` | `/api/questions` | 新着質問一覧を取得する | `200` と質問一覧・ページ情報 |
| `POST` | `/api/questions` | 質問を投稿する | `201` と質問 |
| `GET` | `/api/questions/{questionId}` | 質問詳細と回答を取得する | `200` と質問詳細 |
| `PATCH` | `/api/questions/{questionId}` | 自分の質問を編集する | `200` と質問 |
| `PATCH` | `/api/questions/{questionId}/status` | 質問を閉じる、または再開する | `200` と質問 |
| `POST` | `/api/questions/{questionId}/answers` | 質問に回答を投稿する | `201` と回答 |
| `PATCH` | `/api/answers/{answerId}` | 自分の回答を編集する | `200` と回答 |

### リクエストとレスポンスのたたき台

- 質問の作成は `title` と `body`、回答の作成は `body` を受け付ける。編集は、変更するフィールドを同じ名前で受け付ける。本文は Markdown の文字列として入出力する。
- 質問と回答の作成は `201 Created`、編集は `200 OK` を返し、レスポンスには保存した投稿を含める。
- 質問・回答の ID は DB が連番を採番し、API では正の整数の JSON 数値を返す。DB と API の型は MySQL の `INT` と OpenAPI の `integer` / `int32` を候補とする。この範囲の整数は JavaScript でも正確に扱える。[MySQL の整数型](https://dev.mysql.com/doc/refman/8.4/en/integer-types.html) · [JavaScript の安全な整数](https://developer.mozilla.org/ja/docs/Web/JavaScript/Reference/Global_Objects/Number/MAX_SAFE_INTEGER)
- 質問の基本項目は `id`、`title`、`body`、`status`、`author`、`createdAt`、`updatedAt` とする。質問詳細では `answers` を加え、一覧の各項目では `id`、`title`、`status`、`author`、`createdAt`、`updatedAt` を返す。
- 質問詳細では、閲覧者の権限として質問の `permissions.canEdit` と `permissions.canChangeStatus`、各回答の `permissions.canEdit` を返す。サーバーは書き込み時にも権限を判定する。
- 状態変更では、`status` に `open` または `closed` を指定する。新しい質問の初期状態は `open` とし、権限のある人が現在と同じ状態を指定した場合も成功とする。
- 回答には `id`、`questionId`、`body`、`author`、`createdAt`、`updatedAt` を含める。質問と回答の `author` は `displayName` と `traqId` を持つ。
- プロフィールの更新は `displayName` を受け付ける。プロフィールのレスポンスには `displayName` と `traqId` を含める。
- 質問一覧のページ指定は `page` と `pageSize` とし、レスポンスには `items`、`page`、`pageSize`、`totalCount` を含める。`page` は1から数え、`pageSize` は1〜100件、既定は20件とする。質問は作成日時と質問 ID の降順、詳細の回答は作成日時と回答 ID の昇順で並べる。
- 入力上限はタイトル120文字、本文20,000文字、表示名32文字とする。空文字列と空白文字だけの値は入力エラーとする。
- エラーは HTTP ステータスと、文字列の `message` を含む JSON を返す。

### 境界条件の案

| 項目 | 挙動 |
| --- | --- |
| JSON | API のリクエストとレスポンスは JSON とし、エンドポイント表に示したオブジェクトをレスポンスの最上位に返す |
| 入力文字列 | 上限は Unicode コードポイント数で数える。空白の判定には Unicode の空白文字を使う。本文の改行・空白は保存する。表示名の重複は許可し、投稿者は traQ ID で識別する |
| 利用者の識別 | API は全操作でサーバーが確定した traQ ID を必要とする。所有者と管理者の照合には、認証元が返した表記を使う。ローカルのモック部員も開発設定に登録した ID から選ぶ |
| `PATCH` | 指定した項目だけを更新する。空のオブジェクト、`null`、仕様にない項目を含む書き込み要求は `400` とする。現在と同じ状態への変更は `200` を返し、更新日時は実際に状態が変わったときに更新する |
| 日時 | 日時は UTC の RFC 3339 形式で返す。作成時は `createdAt` と `updatedAt` を同じ値にし、本文・タイトル・状態が実際に変わった投稿の `updatedAt` を更新する |
| 一覧 | `page` 省略時は1ページ目を返す。最終ページを超えた場合は `200` と空の `items`、指定したページ情報、現在の総件数を返す。回答のない質問の `answers` も空の配列とする |
| 作成の再送 | 成功した `POST` ごとに新しい投稿を作成する |
| 保存 | 質問・回答のスキーマはマイグレーションで管理し、起動時は既存データを読み込む。テンプレートの `/initialize` によるサンプルデータの初期化は知恵袋のデータから分離する |

### 基本のエラーステータス案

| ステータス | 条件 |
| --- | --- |
| `400 Bad Request` | ID、ページ指定、JSON、または入力値が不正 |
| `401 Unauthorized` | 利用者を識別できない。ローカルで利用者の指定が欠けているか、登録済みのモック部員に該当しない場合を含む |
| `403 Forbidden` | 識別した利用者が部員に該当しないか、対象の操作の権限がない |
| `404 Not Found` | 指定された質問または回答が存在しない |
| `500 Internal Server Error` | サーバーで予期しない障害が発生した |

## 確認が残っている点

- 最小版の設計確認に含める案は、ローカルでの Vite プロキシ方式、投稿 ID の具体的な型 `INT` / `int32`、エンドポイント表と境界条件の案。
- 部内公開時に決める項目は、実際の認証の接続先、部員資格の判定元、資格失効を反映するタイミング。最小版では開発用のモック部員で動作を検証する。

### 参考事例としての Yahoo!知恵袋

- ベストアンサーの選択で質問が解決済みになり、新規回答の受付を終了する。既存の質問と回答は閲覧でき、選択はやり直せない。[ベストアンサーを選ぶには](https://support.yahoo-net.jp/PccChiebukuro/s/article/H000008094)
- 質問本文の修正は投稿後できず、補足は回答受付中に一度できる。回答の修正はアプリ版で回答受付中かつベストアンサー選択前にできる。[質問の修正](https://support.yahoo-net.jp/PccChiebukuro/s/article/H000015800) · [回答の修正](https://support.yahoo-net.jp/PccChiebukuro/s/article/H000015799)
- 通常の質問は投稿から3日で回答受付が終了する。回答があれば受付終了として残り、回答がなければ取り消される。公式ヘルプが案内する自動再質問は、回答がなかった場合の再投稿である。[質問の掲載期間](https://support.yahoo-net.jp/PccChiebukuro/s/article/H000008120) · [受付期間の変更](https://chiebukuro.yahoo.co.jp/blog/2026/01/16-01.html) · [質問再投稿について](https://support.yahoo-net.jp/SccChiebukuro/s/article/H000010542)
