package handler

import (
	"context"
	"database/sql"

	"github.com/jmoiron/sqlx"
)

type Handler struct {
	db *sqlx.DB
	// admins は管理者の traQ ID。
	admins map[string]bool
}

func New(db *sqlx.DB, admins map[string]bool) *Handler {
	return &Handler{db: db, admins: admins}
}

// readSnapshot は、一覧の件数と中身、質問と回答を同じ時点の状態で読むための設定。
var readSnapshot = &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead}

// inTransaction は run をトランザクションの中で実行する。run がエラーを返したらロールバックする。
func (h *Handler) inTransaction(ctx context.Context, options *sql.TxOptions, run func(tx *sqlx.Tx) error) error {
	tx, err := h.db.BeginTxx(ctx, options)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := run(tx); err != nil {
		return err
	}
	return tx.Commit()
}
