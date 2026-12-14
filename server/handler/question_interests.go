package handler

import (
	"net/http"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
)

// AddQuestionInterest は POST /api/questions/:questionId/interest。
func (h *Handler) AddQuestionInterest(c echo.Context) error {
	return h.setQuestionInterest(c, true)
}

// RemoveQuestionInterest は DELETE /api/questions/:questionId/interest。
func (h *Handler) RemoveQuestionInterest(c echo.Context) error {
	return h.setQuestionInterest(c, false)
}

func (h *Handler) setQuestionInterest(c echo.Context, interested bool) error {
	id, err := pathID(c, "questionId")
	if err != nil {
		return err
	}
	ctx := c.Request().Context()
	me := currentMember(c)
	result := QuestionInterest{Interested: interested}
	err = h.inTransaction(ctx, nil, func(tx *sqlx.Tx) error {
		// 同じ質問への付け外しは、質問の行をロックして件数の集計まで直列に行う。
		if err := tx.GetContext(ctx, &result.ID, `SELECT id FROM qa_questions WHERE id = ? FOR UPDATE`, id); err != nil {
			return notFoundIfNoRows(err, "Question not found")
		}

		query := `DELETE FROM qa_question_interests WHERE question_id = ? AND traq_id = ?`
		if interested {
			query = `INSERT INTO qa_question_interests (question_id, traq_id) VALUES (?, ?)
				ON DUPLICATE KEY UPDATE traq_id = traq_id`
		}
		if _, err := tx.ExecContext(ctx, query, id, me.traqID); err != nil {
			return err
		}
		return tx.GetContext(ctx, &result.InterestCount, `SELECT COUNT(*) FROM qa_question_interests WHERE question_id = ?`, id)
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, result)
}

// ListInterestedMembers は GET /api/questions/:questionId/interested-members。
func (h *Handler) ListInterestedMembers(c echo.Context) error {
	id, err := pathID(c, "questionId")
	if err != nil {
		return err
	}
	ctx := c.Request().Context()
	var rows []struct {
		TraqID      string `db:"traq_id"`
		DisplayName string `db:"display_name"`
	}
	err = h.inTransaction(ctx, readSnapshot, func(tx *sqlx.Tx) error {
		var questionID int32
		if err := tx.GetContext(ctx, &questionID, `SELECT id FROM qa_questions WHERE id = ?`, id); err != nil {
			return notFoundIfNoRows(err, "Question not found")
		}
		return tx.SelectContext(ctx, &rows, `
			SELECT i.traq_id, COALESCE(p.display_name, i.traq_id) AS display_name
			FROM qa_question_interests i LEFT JOIN qa_profiles p ON p.traq_id = i.traq_id
			WHERE i.question_id = ? ORDER BY i.traq_id`, questionID)
	})
	if err != nil {
		return err
	}
	result := InterestedMembers{Items: make([]MemberProfile, 0, len(rows))}
	for _, row := range rows {
		result.Items = append(result.Items, MemberProfile{TraqID: row.TraqID, DisplayName: row.DisplayName})
	}
	return c.JSON(http.StatusOK, result)
}
