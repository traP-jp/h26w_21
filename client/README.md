# client

Vue ベースのフロントエンドです。

## できること

- 「質問する」で現在の画面上にモーダルを開き、質問を投稿できる。`/questions/new` からは一覧の上に開く
- 質問・回答の全文検索および意味検索（ベクトル検索）、カテゴリ・単一タグ・質問者・ステータスでの絞り込み、更新順（初期値）・新着順・回答数順・気になる順・関連度順の切り替え、ページ送り、「気になる」の更新ができる。検索方法（字句検索・ベクトル検索）と並び順は独立して選択できる。関連度順は検索語のあるベクトル検索でのみ利用でき、字句検索への切り替えや検索語の解除で最終更新順に戻る
- 質問詳細から権限に応じて質問の編集・クローズ、タグ編集、回答の投稿・編集、質問・回答へのスタンプ、回答へのハート付与ができる
- OpenAPI に定義した API の型を生成できる
- `oxfmt` / `oxlint` / `vue-tsc` / build で品質チェックできる

## セットアップ

```bash
pnpm --dir client install
```

## 開発

```bash
mise run client
```

開発時は既定で MSW が有効です。Go サーバーや DB を起動せずに、一覧・詳細画面が使う API を試せます。ページの再読み込みでモックデータは初期状態に戻ります。

- `/?category=programming&tag=Go` でカテゴリとタグを組み合わせて検索できます。タグの大文字・小文字は区別します。
- `/questions/42` では自分の質問の編集とクローズ、`/questions/2` では他の部員の未回答の質問への回答を試せます。
- クローズ後も回答の追加と自分の投稿の編集ができます。画面は詳細 API が返す `permissions` を参照します。

### 実 API への切り替え

```bash
VITE_ENABLE_MSW=false mise run client
```

Vite は同じオリジンの `/api` を `http://127.0.0.1:8080` に転送し、`mock-alice` の traQ ID を付加します。`QA_DEV_API_TARGET` で転送先、`QA_DEV_TRAQ_ID` で部員を変更できます。`VITE_API_BASE` を明示した場合は指定先に直接アクセスします。環境変数を変更したら開発サーバーを再起動します。

Go サーバー、MSW、画面で利用できる機能の違いは [API の実装状況](../docs/design-decisions.md#実装状況) を参照してください。

## API クライアントのテスト

```bash
pnpm --dir client run test
```

画面と共通の MSW ハンドラーを Node.js で使い、検索・ページ分割、質問や回答の更新、権限、エラー処理などを検証します。

## OpenAPI 型生成

```bash
pnpm --dir client run codegen
```

生成ファイル:

- `src/gen/api-types.ts`

## Format / Lint / TypeCheck / Build

```bash
pnpm --dir client run fmt
pnpm --dir client run fmt:check
pnpm --dir client run lint
pnpm --dir client exec vue-tsc --noEmit
pnpm --dir client exec vp build
```

## 主なディレクトリ

- `src/lib/api.ts`: API クライアント
- `src/mocks`: MSW モックデータ・ハンドラ・ワーカー設定
- `src/composables/useQuestions.ts`: 質問一覧の取得と「気になる」の更新
- `src/views`: 画面
- `src/components`: UI コンポーネント
- `src/gen`: OpenAPI 生成物

## スタンプ

パレットではスタンプ名を部分検索できます。Enter で先頭候補を選択し、最近使ったスタンプをブラウザに最大 50 件保存します。一覧の取得に失敗した場合はパレットから再試行できます。ローカルの Go API で BOT トークンを使わずに確認する場合は、起動時に `TRAQ_STAMP_PROVIDER=fake` を指定します（画像は透明な PNG です）。個人パレットの同期は行いません。

パレットでスタンプを選ぶたびに 1 回追加します。質問一覧や質問・回答に表示されたスタンプを押すと、自分がまだ付けていなければ 1 回追加し、すでに付けていれば自分の分をすべて取り消します。ポインターを合わせると、スタンプの拡大画像と名前、各メンバーが押した回数分のアイコンを表示します。アイコンは最大 30 個まで表示し、残りの回数は「+N」にまとめます。MSW では質問 #1 と質問 #42 の最初の回答で他の部員の表示も確認できます。

質問へのスタンプは MSW・Go サーバーのどちらでも利用できます（質問詳細に `stamps` が含まれない環境では質問のスタンプ操作を表示しません）。Markdown 本文中の `:stamp:` 記法もスタンプ一覧を使って画像表示します。一覧に `bodyPreview` が含まれていない場合は、画面に入ったカードの詳細を取得し、本文からプレビューを作ります。

- カテゴリ分類は [traQ_S-UI](https://github.com/traPtitech/traQ_S-UI) の `unicode_emojis.json` を使用しています。[MIT ライセンス](src/assets/traq/LICENSE)
- MSW 用の [サンプル画像](src/mocks/data/twemoji.json) は [Twemoji v14.0.2](https://github.com/twitter/twemoji/tree/v14.0.2) の SVG を JSON にまとめたものです。Graphics © Twitter, Inc. and other contributors, [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

## 「気になる」のホバー表示

一覧と詳細でボタンにポインターを合わせるかキーボードでフォーカスすると、ユーザーのアイコンを最大30人分横に並べ、残りの人数を「+N」で表示します。アイコンにポインターを合わせると表示名と traQ ID を確認できます。表示できるユーザーがいない場合は何も表示しません。Go API では他の部員の情報は非公開のため、自分が付けているときだけ自分のアイコンが表示されます。MSW の質問 #1 では、他の部員のアイコンを含む表示も確認できます。
