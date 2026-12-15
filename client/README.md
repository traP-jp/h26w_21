# client

Vue ベースのフロントエンドです。

## できること

- 「質問する」で現在の画面上にモーダルを開き、質問を投稿できる。`/questions/new` からは一覧の上に開く
- 質問・回答の全文検索、カテゴリ・単一タグ・ステータスでの絞り込み、更新順（初期値）・新着順・回答数順・気になる順の切り替え、ページ送り、「気になる」の更新ができる
- 質問詳細から権限に応じて質問の編集・クローズ、回答の投稿・編集ができる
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

- `/?category=SysAd&tag=Go` でカテゴリとタグを組み合わせて検索できます。タグの大文字・小文字は区別します。
- `/questions/42` では自分の質問の編集とクローズ、`/questions/2` では他の部員の未回答の質問への回答を試せます。
- クローズ後も回答の追加と自分の投稿の編集ができます。画面は詳細 API が返す `permissions` を参照します。

### 実 API への切り替え

```bash
VITE_ENABLE_MSW=false mise run client
```

Vite は同じオリジンの `/api` を `http://127.0.0.1:8080` に転送し、`mock-alice` の traQ ID を付加します。`QA_DEV_API_TARGET` で転送先、`QA_DEV_TRAQ_ID` で部員を変更できます。`VITE_API_BASE` を明示した場合は指定先に直接アクセスします。環境変数を変更したら開発サーバーを再起動します。

現行の Go サーバーには [OpenAPI 0.2.0 との仕様差分](../docs/backend-api.md#現行実装からの移行) があります。接続先が未対応の操作は MSW で確認してください。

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
