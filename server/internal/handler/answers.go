package handler

import (
	"net/http"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
)

type writeAnswerRequest struct {
	Body *string `json:"body"`
}

func bindAnswerBody(c echo.Context) (string, error) {
	var req writeAnswerRequest
	if err := bindJSON(c, &req); err != nil {
		return "", err
	}
	if req.Body == nil {
		return "", badRequest("body is required")
	}
	if err := checkText("body", *req.Body, maxBodyLength); err != nil {
		return "", err
	}
	return *req.Body, nil
}

// CreateAnswer は POST /api/questions/:questionId/answers。閉じた質問や自分の質問にも回答できる。
func (h *Handler) CreateAnswer(c echo.Context) error {
	questionID, err := pathID(c, "questionId")
	if err != nil {
		return err
	}
	body, err := bindAnswerBody(c)
	if err != nil {
		return err
	}

	ctx := c.Request().Context()
	me := currentMember(c)
	var created answerRow
	err = h.inTransaction(ctx, nil, func(tx *sqlx.Tx) error {
		// 質問が存在するときだけ 1 行挿入する。
		result, err := tx.ExecContext(ctx, `
			INSERT INTO qa_answers (question_id, author_id, body, created_at, updated_at)
			SELECT id, ?, ?, UTC_TIMESTAMP(6), UTC_TIMESTAMP(6) FROM qa_questions WHERE id = ?`,
			me.traqID, body, questionID)
		if err != nil {
			return err
		}
		inserted, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if inserted == 0 {
			return echo.NewHTTPError(http.StatusNotFound, "Question not found")
		}
		id, err := result.LastInsertId()
		if err != nil {
			return err
		}
		created, err = readAnswer(ctx, tx, int32(id))
		return err
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, created.answer())
}

// UpdateAnswer は PATCH /api/answers/:answerId。回答者本人が本文を更新する。
func (h *Handler) UpdateAnswer(c echo.Context) error {
	id, err := pathID(c, "answerId")
	if err != nil {
		return err
	}
	body, err := bindAnswerBody(c)
	if err != nil {
		return err
	}

	ctx := c.Request().Context()
	me := currentMember(c)
	var saved answerRow
	err = h.inTransaction(ctx, nil, func(tx *sqlx.Tx) error {
		var current answerRow
		err := tx.GetContext(ctx, &current, `SELECT author_id, body FROM qa_answers WHERE id = ? FOR UPDATE`, id)
		if err != nil {
			return notFoundIfNoRows(err, "Answer not found")
		}
		if me.traqID != current.AuthorID {
			return echo.NewHTTPError(http.StatusForbidden, "You cannot change this answer")
		}
		if body != current.Body {
			_, err := tx.ExecContext(ctx, `
				UPDATE qa_answers SET body = ?, updated_at = UTC_TIMESTAMP(6) WHERE id = ?`, body, id)
			if err != nil {
				return err
			}
		}
		saved, err = readAnswer(ctx, tx, id)
		return err
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, saved.answer())
}
