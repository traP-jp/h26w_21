# `GET /api/questions`

指定した条件をすべて満たす質問を検索し、ページ単位で返します。

## クエリパラメータ

パラメータはすべて任意です。`tag` 以外の同じパラメータの複数指定、空文字、不正な値は `400 Bad Request` になります。

| パラメータ | 既定値 | 内容 |
| --- | --- | --- |
| `fullText` | 指定なし | タイトル・質問本文・回答本文を字句で OR 検索する。`vectorQuery` とは同時に指定できない。 |
| `vectorQuery` | 指定なし | タイトル・質問本文・回答本文を意味的な近さでベクトル検索する。`fullText` とは同時に指定できない。 |
| `author` | 指定なし | 質問者の traQ ID（先頭の `@` を除く）と大文字・小文字を区別して完全一致で絞り込む。 |
| `category` | 指定なし | カテゴリ ID の完全一致で絞り込む。`all` または省略で全カテゴリを対象にする。未定義の値は `400 Bad Request` になる。 |
| `tag` | 指定なし | 指定したタグがすべて付いた質問。大文字と小文字を区別して完全一致で AND 絞り込みする。最大 50 個のタグを指定できる。 |
| `status` | 指定なし | `open` は受付中、`closed` はクローズ済みの質問を返す。省略時は両方を含む。 |
| `unanswered` | 指定なし | `true` は回答が 0 件、`false` は 1 件以上の質問を返す。省略時は回答数を問わない。小文字の `true` と `false` のみ受け付け、`1`、`0`、`TRUE` などは `400 Bad Request` になる。 |
| `page` | `1` | 1 以上の整数 |
| `pageSize` | `20` | 1 以上 100 以下の整数 |
| `sort` | `newest` または `relevance` | `newest` は新着順、`updated` は最終活動順、`interest` は気になる順、`answers` は回答数順、`relevance` は検索の関連度順。省略時は `fullText` または `vectorQuery` 指定時のみ `relevance`、それ以外は `newest` になる。`fullText` と `vectorQuery` をどちらも指定せずに `relevance` を指定すると `400 Bad Request` になる。 |

## レスポンス

成功時は `200 OK` で `QuestionPage` を返します。該当なし、または最終ページを超えた場合も `200 OK` で空の `items` とページ情報・件数を返します。

| 項目 | 内容 |
| --- | --- |
| `items` | [`Question`](./response-types.md#question) の配列 |
| `page` | 現在のページ番号 |
| `pageSize` | 1 ページの件数 |
| `total` | 検索条件に一致した質問の総数。ページ分割前に集計する。 |
| `unansweredCount` | 全体の未回答件数。検索条件やページにかかわらず、`status=open` かつ `answerCount` が 0 の質問を集計する。 |

```json
{
  "items": [
    {
      "id": 42,
      "title": "Vue の型定義について",
      "body": "型を共有する方法を教えてください。",
      "status": "open",
      "category": "programming",
      "tags": ["Vue", "TypeScript"],
      "answerCount": 1,
      "author": {"traqId": "alice", "displayName": "Alice"},
      "createdAt": "2026-12-15T01:00:00.000000Z",
      "updatedAt": "2026-12-15T01:00:00.000000Z",
      "lastActivityAt": "2026-12-15T01:10:00.000000Z",
      "closedAt": null,
      "interested": false,
      "interestCount": 1,
      "interestedMembers": [
        {"traqId": "alice", "displayName": "Alice"}
      ],
      "unreadCount": 0,
      "stamps": []
    }
  ],
  "page": 1,
  "pageSize": 20,
  "total": 1,
  "unansweredCount": 0
}
```

## 検索仕様

### 全文検索（`fullText`）

- タイトル・質問本文・すべての回答本文を対象に字句検索します。質問本文と回答本文は保存されている Markdown 文字列をそのまま対象にします。カテゴリ ID・タグ名・投稿者情報は検索対象外です。
- 検索文字列は前後の空白を含めて 500 文字までで、空文字や空白のみの指定は `400 Bad Request` です。分割後の語数に上限はありません。
- 照合時は前後の空白を除き、半角・全角スペースなどの連続する空白文字で区切ります。引用符によるフレーズ検索、除外指定、ワイルドカードなどの検索構文は解釈せず、入力された語や記号をそのまま照合します。
- 大文字と小文字、ひらがなとカタカナ、全角と半角を区別せず、濁点・半濁点・小書き仮名・アクセントは区別したうえで、いずれかの語が検索対象に部分一致する質問を返します。照合ルールで同じとみなす語が重複しているときは 1 種類にまとめます。
- タイトル、質問本文、別々の回答に語が分かれていても、その質問に対する一致として扱います。複数の回答に一致しても、質問を 1 件として `total` を集計し、ページを分けます。
- `sort=relevance` では、一致した語の種類数が多い順に並べ、同じ場合はタイトル・質問本文・すべての回答本文で一致した合計件数が多い質問を優先します。件数はタイトル・質問本文・回答本文ごとに分けて数え、同じ語が重なって現れる箇所は重ならない回数だけを数えます。異なる語が同じ箇所に重なる場合は、それぞれの語で別々に数えて合計します。
- タイトル・質問本文・回答本文の間での重み付けや、「気になる」数などによる重み付けは行いません。レスポンスは通常の一覧と同じ `QuestionPage` であり、一致件数や一致箇所は含めません。

### ベクトル検索（`vectorQuery`）

- タイトル・質問本文・すべての回答本文を対象に意味的な近さで検索します。カテゴリ ID・タグ名・投稿者情報は検索対象外です。
- 検索文字列は前後の空白を含めて 500 文字までで、空文字や空白のみの指定は `400 Bad Request` です。前後の空白を除いた文字列を分割せずに検索クエリとして使います。
- 質問本体と各回答をそれぞれ評価し、同じ質問に属する中で最も高い類似度をその質問のスコアとして使います。一定の類似度を満たす質問のみを結果と `total` に含め、複数の回答が一致しても質問を 1 件として集計します。
- 質問のタイトルと本文を合わせた文字列や、各回答の本文が 8,192 文字を超える場合は先頭 8,192 文字までが検索対象になります。
- レスポンスの形式は通常の一覧と同じ `QuestionPage` であり、各項目に類似度スコアや一致箇所は含めません。`sort=relevance` は純粋な類似度の降順で並べ、「気になる」数などによる重み付けは行いません。
- 質問や回答の投稿および編集は、ベクトル検索が利用できない状態でも通常どおり成功します。投稿や本文編集の直後はベクトル検索への反映までわずかな遅延が生じ、反映前の投稿はベクトル検索に一致しません。
- ベクトル検索が未設定または一時障害の場合は `503 Service Unavailable` を返します。

### 絞り込み条件の併用と `tag`・`author`

- `fullText` と `vectorQuery` は同時に指定できません。両方指定すると `400 Bad Request` です。
- `category`、`tag`、`author`、`status`、`unanswered` はどちらの検索とも併用でき、単独でも指定できます。
- `category` に指定できる値は `creation`、`programming`、`study`、`life`、`relationship`、`other`、および全カテゴリを意味する `all` です（大文字と小文字を区別）。
- `tag` には 1〜32 文字のタグ名を指定します。複数回指定すると（例: `?tag=Vue&tag=TypeScript`）、指定したタグをすべて持つ質問を AND 検索で返します。同じタグを重複して指定した場合は重複を除いて検索します。重複を含めて 51 回以上指定した場合や、空文字、表示用の先頭の `#`、前後の空白、改行を含む値が含まれる場合は `400 Bad Request` です。
- `author` には質問者の traQ ID を半角英数字・ハイフン・アンダースコアの 1〜32 文字で指定します。表示名や回答者の ID は照合しません。`@alice` のように先頭に `@` を付けると `400 Bad Request` です。形式が正しくても該当する質問がなければ `200 OK` で `items: []`、`total: 0` を返します。

### 検索例

- 「Vue 型」でも「Vue　型」でも、タイトルが「Vue の型定義」の質問に一致します。
- `GET /api/questions?fullText=Vue%20TypeScript` は、「Vue」または「TypeScript」を含む質問を OR 検索し、両方の語を含む質問や一致件数が多い質問を上位に並べて返します。
- `GET /api/questions?author=alice` は、質問者の traQ ID が `alice` の質問だけを返します。
- `GET /api/questions?tag=Vue&tag=TypeScript` は、`Vue` と `TypeScript` の両方のタグが付いた質問だけを返します。
- `GET /api/questions?fullText=vue&author=alice&category=programming&tag=TypeScript&sort=updated` は、すべての条件を満たす質問を最終活動順に返します。
- `GET /api/questions?vectorQuery=%E3%83%86%E3%82%B9%E3%83%88%E3%82%B3%E3%83%B3%E3%83%86%E3%83%8A%E3%81%AE%E5%85%B1%E6%9C%89` は、質問と回答の意味的な近さで検索し、関連度順に返します。
- `GET /api/questions?vectorQuery=%E3%83%86%E3%82%B9%E3%83%88&category=programming&sort=newest` は、`programming` カテゴリの質問をベクトル検索し、新着順に返します。
- `GET /api/questions?status=open&unanswered=true` は未回答タブの条件です。`unanswered=true` だけなら、回答がないまま閉じた質問も含みます。
- `GET /api/questions?status=open&sort=answers` は受付中の質問を回答数が多い順に返します。

## 補足

- 絞り込み後、指定したキーの降順に並べてからページを分けます。`newest` は `createdAt`、`updated` は `lastActivityAt`、`interest` は `interestCount`、`answers` は `answerCount`、`relevance` は `fullText` の関連度またはベクトル検索の類似度を使います。
- 同順位の場合は作成日時が新しい質問を優先し、作成日時も同じなら質問 ID が大きい順に返します。
- `updatedAt`、`lastActivityAt`、`closedAt` の更新規則は [質問の日時更新規則](../backend-api.md#質問の日時更新規則) を参照してください。
