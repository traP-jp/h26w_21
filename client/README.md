# client

Vue ベースのフロントエンドです。

## できること

- MSW で質問の検索・絞り込み・ページ送り・「気になる」の更新を試せる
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

デフォルトの API ベース URL は `http://localhost:8080` です。
必要なら `VITE_API_BASE` を設定してください。

モックデータは MSW（`src/mocks/`）で管理しており、開発サーバー（`dev`）ではデフォルトで有効になります。
開発時に実バックエンドへ接続する場合は `VITE_ENABLE_MSW=false` を設定してください。
質問 API は現在 MSW にのみ実装されています。MSW を無効にした場合や本番ビルドでは、質問 API を提供する接続先が必要です。

初期のモックデータは4件で、標準の1ページ20件ではすべて1ページに収まります。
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
