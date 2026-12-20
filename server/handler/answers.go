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
	var question struct {
		AuthorID string `db:"author_id"`
		Title    string `db:"title"`
	}
	err = h.inTransaction(ctx, nil, func(tx *sqlx.Tx) error {
		if err := tx.GetContext(ctx, &question, `SELECT author_id, title FROM qa_questions WHERE id = ? FOR UPDATE`, questionID); err != nil {
			return notFoundIfNoRows(err, "Question not found")
		}
		now, err := dbNow(ctx, tx)
		if err != nil {
			return err
		}
		result, err := tx.ExecContext(ctx, `
			INSERT INTO qa_answers (question_id, author_id, body, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?)`,
			questionID, me.traqID, body, now, now)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE qa_questions SET last_activity_at = ? WHERE id = ?`, now, questionID); err != nil {
			return err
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
	h.notifyVectorIndex()
	h.notifyAnswerCreated(me.traqID, question.AuthorID, questionID, question.Title, body)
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
	// トランザクション内でロック前に非ロック SELECT を行うと MVCC Read View が固定されるため、
	// 不変の question_id はトランザクション開始前に取得し、ロック取得後に最新の行とリアクションを読む。
	var questionID int32
	if err := h.db.GetContext(ctx, &questionID, `SELECT question_id FROM qa_answers WHERE id = ?`, id); err != nil {
		return notFoundIfNoRows(err, "Answer not found")
	}

	var saved answerRow
	var stampsByAnswer map[int32][]StampReaction
	var bodyChanged bool
	err = h.inTransaction(ctx, nil, func(tx *sqlx.Tx) error {
		if err := tx.GetContext(ctx, &questionID, `SELECT id FROM qa_questions WHERE id = ? FOR UPDATE`, questionID); err != nil {
			return notFoundIfNoRows(err, "Question not found")
		}
		var current answerRow
		if err := tx.GetContext(ctx, &current, `SELECT id, question_id, author_id, body FROM qa_answers WHERE id = ? FOR UPDATE`, id); err != nil {
			return notFoundIfNoRows(err, "Answer not found")
		}
		if me.traqID != current.AuthorID {
			return echo.NewHTTPError(http.StatusForbidden, "You cannot change this answer")
		}
		if body != current.Body {
			bodyChanged = true
			now, err := dbNow(ctx, tx)
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `
				UPDATE qa_answers SET body = ?, updated_at = ? WHERE id = ?`, body, now, id); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `
				UPDATE qa_questions SET last_activity_at = ? WHERE id = ?`, now, current.QuestionID); err != nil {
				return err
			}
		}
		saved, err = readAnswer(ctx, tx, id)
		if err != nil {
			return err
		}
		stampsByAnswer, err = loadAnswerStamps(ctx, tx, []int32{id}, me.traqID)
		return err
	})
	if err != nil {
		return err
	}
	if bodyChanged {
		h.notifyVectorIndex()
	}
	res := saved.answer()
	if stamps := stampsByAnswer[id]; stamps != nil {
		res.Reactions.Stamps = stamps
	}
	return c.JSON(http.StatusOK, res)
}
