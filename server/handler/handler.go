package handler

import (
	"context"
	"database/sql"

	"github.com/jmoiron/sqlx"
)

type Handler struct {
	db          *sqlx.DB
	vectorIndex *VectorIndex
	stampStore  *StampStore
	fileStorage FileStorage
	notifier    Notifier
	appBaseURL  string
}

func New(db *sqlx.DB) *Handler {
	return &Handler{db: db}
}

func NewWithVectorIndex(db *sqlx.DB, vectorIndex *VectorIndex) *Handler {
	return &Handler{db: db, vectorIndex: vectorIndex}
}

func (h *Handler) WithStampStore(store *StampStore) *Handler {
	h.stampStore = store
	return h
}

func (h *Handler) WithFileStorage(storage FileStorage) *Handler {
	h.fileStorage = storage
	return h
}

func (h *Handler) notifyVectorIndex() {
	if h.vectorIndex != nil {
		h.vectorIndex.Notify()
	}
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
