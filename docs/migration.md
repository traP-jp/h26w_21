# DB スキーマの変更

DB のテーブル定義を変えるときの手順と注意点です。AI エージェントにスキーマを変更させるときも、この文書に従わせてください。

## 仕組み

DB の形は [server/schema/schema.sql](../server/schema/schema.sql) の `CREATE TABLE` で宣言します。サーバーは起動するたびに、[sqldef](https://github.com/sqldef/sqldef) で今の DB と `schema.sql` を比べ、差分を埋める SQL を作って実行します。開発環境でも本番環境でも同じです。

- `ALTER TABLE` は書きません。`schema.sql` の `CREATE TABLE` を書き換えます。
- マイグレーションファイルや up/down はありません。
- DB がすでに `schema.sql` の形なら、何も実行しません。
- 実行した SQL は、サーバーのログに `schema:` を先頭に付けて出ます。
- SQL の実行に失敗すると、サーバーは起動しません。MySQL ではテーブル定義の変更を取り消せないため、失敗より前に実行された SQL は反映されたまま残ります。

開発環境では、`schema.sql` を保存すると air がサーバーを再起動し、すぐに反映されます。

## 変更の種類ごとの注意

| 変更 | `schema.sql` での書き方 | 注意 |
| --- | --- | --- |
| テーブル・列・インデックスを足す | そのまま書き足す | 行があるテーブルに `NOT NULL` の列を `DEFAULT` なしで足すと、既存の行は型の暗黙の値（文字列なら空文字、数値なら 0）で埋まります。別の値にしたいなら `DEFAULT` を書きます |
| 消す | 定義を消す | DB からは消えません（下記） |
| 名前を変える | `-- @renamed from=旧名` を付ける | 付け忘れるとデータが消えたように見えます（下記） |
| 型を変える | 型を書き換える | 入りきらないデータがあると失敗し、サーバーが起動しません。例：`VARCHAR(32)` を `VARCHAR(4)` に縮めたときに、5 文字以上の値がある |
| 列を分ける、値を変換して移す | 書けない | 段階に分けます（下記） |

### 消す

`schema.sql` から定義を消しても、sqldef は `DROP` を実行しません。ログには次のように、スキップしたことだけが出ます。

```
schema: -- Skipped: ALTER TABLE users DROP COLUMN `memo`;
```

列やテーブルは、データごと DB に残ります。本当に消すときは、不要になったことを確かめてから、その SQL を手で実行します。開発環境なら、DB を作り直しても構いません。

### 名前を変える

列名を変えるときは、新しい名前の行に `-- @renamed from=旧名` を付けます。

```sql
CREATE TABLE users (
  id INT PRIMARY KEY,
  display_name VARCHAR(32) NOT NULL -- @renamed from=name
);
```

```
schema: ALTER TABLE users CHANGE COLUMN `name` display_name varchar(32) NOT NULL;
```

テーブル名は `CREATE TABLE` の行に付けます。インデックス名も同じ書き方で変えられます。

```sql
CREATE TABLE users ( -- @renamed from=members
```

**注記を付け忘れると、名前の変更ではなく「新しい列の追加」と「古い列の削除」になります。** 削除はスキップされるので、古い列はデータごと残ります。一方、アプリが読む新しい列は空になり、データが消えたように見えます。ログでは次のように出ます。

```
schema: ALTER TABLE users ADD COLUMN display_name varchar(32) NOT NULL AFTER id;
schema: -- Skipped: ALTER TABLE users DROP COLUMN `name`;
```

`ADD COLUMN` と `Skipped: ... DROP COLUMN` が対になって出たら、注記の付け忘れを疑ってください。

注記は、名前の変更が反映された後も残しておいて構いません。2 回目以降は何もしません。消すのは、本番を含むすべての環境に反映された後にします。反映前の環境が残っているうちに消すと、その環境では付け忘れと同じことが起きます。

### 列を分ける、値を変換して移す

`schema.sql` には最終的な形しか書けないため、既存の値を変換して別の列に移すような変更は表現できません。次の順に、別々の変更として進めます。

1. 新しい列を足す
2. 既存の値を、手で書いた SQL で新しい列にコピーする
3. アプリのコードを新しい列を使うように変える
4. 古い列を `schema.sql` から消し、不要になったことを確かめてから DB からも消す

## PR を出す前に

スキーマを変えた PR は、**データが入った開発用 DB で一度反映を試してから**出してください。空の DB では成功しても、データがあると失敗する変更や、データが消えたように見える変更があるためです。

1. 変更前の DB をバックアップします。`main` の形でデータが入っている状態で取ります。

   ```bash
   mise run db-dump
   ```

   バックアップは `.db-backups/dev.sql` に保存されます。このファイルは Git の管理対象外です。

2. `schema.sql` を書き換えます。サーバーが再起動したら、ログの `schema:` の行を読み、実行された SQL が意図どおりか確かめます。特に次の 2 つを見ます。
   - 意図しない `-- Skipped:` が出ていないか
   - 名前の変更が `CHANGE COLUMN` や `RENAME` になっているか。`ADD COLUMN` と `Skipped: ... DROP` の組になっていないか

3. やり直すときは、バックアップを戻してからサーバーを再起動します。何度でも同じ状態から試せます。

   ```bash
   mise run db-restore
   docker compose restart server
   ```

4. テストを実行します。

   ```bash
   mise run server-test
   ```

5. PR の説明に、ログに出た `schema:` の SQL を貼ります。レビューする人が、DB に何が起きるかを確認できるようにするためです。

## 開発用 DB を作り直す

開発用 DB のデータは捨てて構いません。おかしな状態になったら、作り直すのが一番早い方法です。

```bash
docker compose down -v
mise run server
```

## 本番に反映する前に

本番は、デプロイしたサーバーが起動したときに反映されます。デプロイの前に、本番 DB のバックアップを取ってください。本番には開発用 DB と違うデータが入っているため、ローカルで成功した変更が本番で失敗することがあります。不安な変更は、本番と同じ形のデータを入れた staging 環境で先に試します。

## AI エージェント向けの要点

- スキーマを変えるときは `server/schema/schema.sql` の `CREATE TABLE` だけを書き換える。`ALTER TABLE` やマイグレーションファイルは作らない。
- 列・テーブル・インデックスの名前を変えるときは、必ず `-- @renamed from=旧名` を付ける。
- 定義を消しても DB からは消えない。消したいときは、人間に確認してから手で `DROP` する。
- 型を縮める変更や、値の変換を伴う変更をするときは、人間に確認する。
- 変更したら「PR を出す前に」の手順で反映を試し、ログの `schema:` の SQL を PR の説明に貼る。
