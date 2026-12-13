# 部員の識別子に traQ ID を使う

質問・回答の所有者、プロフィール、管理者の識別に、部内システム間で共通して利用できる固定の traQ ID を使う。表示する識別子と所有者の照合に使う識別子が揃い、traQ の公開アイコン API にも同じ値を渡せる。これにより、投稿者情報を表示するときにユーザー UUID から名前を引き直す処理を省ける。[traP の traQ ID の解説](https://trap.jp/post/1854/#idの重要性) · [traQ の公開アイコン API](https://github.com/traPtitech/traQ/blob/master/docs/v3-api.yaml#L2943-L2975)
