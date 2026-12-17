package handler

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
)

var stampIDPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func parseStampID(c echo.Context) (string, error) {
	raw := c.Param("stampId")
	if !stampIDPattern.MatchString(raw) {
		return "", badRequest("stampId must be a hyphenated 36-character UUID")
	}
	return strings.ToLower(raw), nil
}

// AddAnswerHeart は POST /api/answers/:answerId/heart。質問者が回答にハートを付ける。
func (h *Handler) AddAnswerHeart(c echo.Context) error {
	return h.setAnswerHeart(c, true)
}

// RemoveAnswerHeart は DELETE /api/answers/:answerId/heart。質問者が回答のハートを取り消す。
func (h *Handler) RemoveAnswerHeart(c echo.Context) error {
	return h.setAnswerHeart(c, false)
}

func (h *Handler) setAnswerHeart(c echo.Context, hearted bool) error {
	answerID, err := pathID(c, "answerId")
	if err != nil {
		return err
	}

	ctx := c.Request().Context()
	me := currentMember(c)
	var reactions AnswerReactions
	err = h.inTransaction(ctx, nil, func(tx *sqlx.Tx) error {
		var answer struct {
			ID         int32 `db:"id"`
			QuestionID int32 `db:"question_id"`
		}
		if err := tx.GetContext(ctx, &answer, `SELECT id, question_id FROM qa_answers WHERE id = ? FOR UPDATE`, answerID); err != nil {
			return notFoundIfNoRows(err, "Answer not found")
		}
		var questionAuthorID string
		if err := tx.GetContext(ctx, &questionAuthorID, `SELECT author_id FROM qa_questions WHERE id = ?`, answer.QuestionID); err != nil {
			return err
		}
		if questionAuthorID != me.traqID {
			return echo.NewHTTPError(http.StatusForbidden, "Only the question author can heart answers")
		}
		if _, err := tx.ExecContext(ctx, `UPDATE qa_answers SET hearted = ? WHERE id = ?`, hearted, answerID); err != nil {
			return err
		}
		reactions, err = readAnswerReactions(ctx, tx, answerID, me.traqID)
		return err
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, reactions)
}

// AddAnswerStamp は POST /api/answers/:answerId/stamps/:stampId。回答にスタンプを付ける。
func (h *Handler) AddAnswerStamp(c echo.Context) error {
	return h.setAnswerStamp(c, true)
}

// RemoveAnswerStamp は DELETE /api/answers/:answerId/stamps/:stampId。自分のスタンプを取り消す。
func (h *Handler) RemoveAnswerStamp(c echo.Context) error {
	return h.setAnswerStamp(c, false)
}

func (h *Handler) setAnswerStamp(c echo.Context, stamped bool) error {
	answerID, err := pathID(c, "answerId")
	if err != nil {
		return err
	}
	stampID, err := parseStampID(c)
	if err != nil {
		return err
	}

	ctx := c.Request().Context()
	if stamped && h.stampStore != nil {
		exists, err := h.stampStore.Exists(ctx, stampID)
		if err != nil {
			if errors.Is(err, ErrStampServiceUnavailable) {
				return echo.NewHTTPError(http.StatusServiceUnavailable, "Stamp service is unavailable")
			}
			return err
		}
		if !exists {
			return echo.NewHTTPError(http.StatusNotFound, "Stamp not found")
		}
	}
	me := currentMember(c)
	var reactions AnswerReactions
	err = h.inTransaction(ctx, nil, func(tx *sqlx.Tx) error {
		var existingID int32
		if err := tx.GetContext(ctx, &existingID, `SELECT id FROM qa_answers WHERE id = ? FOR UPDATE`, answerID); err != nil {
			return notFoundIfNoRows(err, "Answer not found")
		}
		if stamped {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO qa_answer_stamps (answer_id, stamp_id, created_at)
				VALUES (?, ?, UTC_TIMESTAMP(6))
				ON DUPLICATE KEY UPDATE answer_id = answer_id`, answerID, stampID); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO qa_answer_stamp_members (answer_id, stamp_id, traq_id, count)
				VALUES (?, ?, ?, 1)
				ON DUPLICATE KEY UPDATE count = count + 1`, answerID, stampID, me.traqID); err != nil {
				return err
			}
		} else {
			if _, err := tx.ExecContext(ctx, `
				DELETE FROM qa_answer_stamp_members
				WHERE answer_id = ? AND stamp_id = ? AND traq_id = ?`, answerID, stampID, me.traqID); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `
				DELETE FROM qa_answer_stamps
				WHERE answer_id = ? AND stamp_id = ?
				  AND NOT EXISTS (
					SELECT 1 FROM qa_answer_stamp_members m
					WHERE m.answer_id = qa_answer_stamps.answer_id
					  AND m.stamp_id = qa_answer_stamps.stamp_id
				  )`, answerID, stampID); err != nil {
				return err
			}
		}
		reactions, err = readAnswerReactions(ctx, tx, answerID, me.traqID)
		return err
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, reactions)
}

func loadAnswerStamps(ctx context.Context, tx *sqlx.Tx, answerIDs []int32, viewerID string) (map[int32][]StampReaction, error) {
	result := make(map[int32][]StampReaction, len(answerIDs))
	if len(answerIDs) == 0 {
		return result, nil
	}
	query, args, err := sqlx.In(`
		SELECT s.answer_id, s.stamp_id, s.created_at,
		       CAST(SUM(m.count) AS SIGNED) AS count,
		       CAST(COALESCE(SUM(CASE WHEN m.traq_id = ? THEN m.count ELSE 0 END), 0) AS SIGNED) AS my_count
		FROM qa_answer_stamps s
		JOIN qa_answer_stamp_members m
		  ON m.answer_id = s.answer_id AND m.stamp_id = s.stamp_id
		WHERE s.answer_id IN (?)
		GROUP BY s.answer_id, s.stamp_id, s.created_at
		ORDER BY s.answer_id ASC, s.created_at ASC, s.stamp_id ASC`, viewerID, answerIDs)
	if err != nil {
		return nil, err
	}
	var rows []struct {
		AnswerID  int32     `db:"answer_id"`
		StampID   string    `db:"stamp_id"`
		CreatedAt time.Time `db:"created_at"`
		Count     int32     `db:"count"`
		MyCount   int32     `db:"my_count"`
	}
	if err := tx.SelectContext(ctx, &rows, tx.Rebind(query), args...); err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.AnswerID] = append(result[row.AnswerID], StampReaction{
			StampID:   row.StampID,
			Count:     row.Count,
			MyCount:   row.MyCount,
			Stamped:   row.MyCount > 0,
			CreatedAt: formatTimestamp(row.CreatedAt),
		})
	}
	return result, nil
}

func readAnswerReactions(ctx context.Context, tx *sqlx.Tx, answerID int32, viewerID string) (AnswerReactions, error) {
	var hearted bool
	if err := tx.GetContext(ctx, &hearted, `SELECT hearted FROM qa_answers WHERE id = ?`, answerID); err != nil {
		return AnswerReactions{}, err
	}
	stampsByAnswer, err := loadAnswerStamps(ctx, tx, []int32{answerID}, viewerID)
	if err != nil {
		return AnswerReactions{}, err
	}
	stamps := stampsByAnswer[answerID]
	if stamps == nil {
		stamps = []StampReaction{}
	}
	return AnswerReactions{Hearted: hearted, Stamps: stamps}, nil
}
