# client

Vue ベースのフロントエンドです。

## できること

- MSW で質問の検索・絞り込み・ページ送り・「気になる」の更新を試せる
- 「質問する」で現在の画面上にモーダルを開き、質問を投稿できる。`/questions/new` からは一覧の上に開く
- 質問作成・編集時のカテゴリとタグは MSW のデータ構造に合わせており、実 API との接続には仕様の調整が必要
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

開発中は Vite が同じオリジンの `/api` を `http://127.0.0.1:8080` に転送し、`mock-alice` の traQ ID を付加します。`QA_DEV_API_TARGET` で転送先、`QA_DEV_TRAQ_ID` で部員を変更できます。変更時は Vite を起動し直します。

```bash
QA_DEV_TRAQ_ID=mock-bob mise run client
```

コンテナ内でフロントエンドを動かす `mise run dev-full` でも `QA_DEV_TRAQ_ID` を指定できます。`VITE_API_BASE` を明示した場合、クライアントは指定先に直接アクセスします。

ホーム画面は、検索・絞り込み・「気になる」を含む MSW（`src/mocks/`）の API を使います。開発サーバーでは MSW が既定で有効です。最小版のバックエンド API を直接試す手順は [サーバーの開発手順](../server/README.md#開発起動) を参照してください。

初期のモックデータは5件で、標準の1ページ20件ではすべて1ページに収まります。
ページ送りを手動で確認するには、`src/lib/question.ts` の `DEFAULT_QUESTION_PAGE_SIZE` を一時的に `2` に変更してください。確認後は `20` に戻してください。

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
